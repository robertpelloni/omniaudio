package audio

import (
	"sync"
	"testing"
	"time"

	signal "github.com/robertpelloni/omniaudio/signal"
)

func TestSynthesizerPolyphony(t *testing.T) {
	synth := NewSynthesizer()

	if synth.Polyphony() != 8 {
		t.Errorf("Expected default polyphony to be 8, got %d", synth.Polyphony())
	}

	synth.SetPolyphony(16)
	if synth.Polyphony() != 16 {
		t.Errorf("Expected polyphony to be 16 after setting, got %d", synth.Polyphony())
	}
}

func TestSynthesizerSignalEmission(t *testing.T) {
	el := signal.GetEventLoop()
	go el.Run()
	defer el.Stop()

	synth := NewSynthesizer()

	var wg sync.WaitGroup
	wg.Add(1)

	var emittedPolyphony int
	signalReceived := false

	synth.PolyphonyChanged.Connect(func(args ...interface{}) {
		defer wg.Done()
		signalReceived = true
		if len(args) > 0 {
			if v, ok := args[0].(int); ok {
				emittedPolyphony = v
			}
		}
	})

	synth.SetPolyphony(12)

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		if !signalReceived {
			t.Fatal("Expected PolyphonyChanged signal to be dispatched")
		}
		if emittedPolyphony != 12 {
			t.Errorf("Expected emitted polyphony to be 12, got %d", emittedPolyphony)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Timeout waiting for PolyphonyChanged signal via EventLoop")
	}
}

func TestSynthesizerNoteOnOff(t *testing.T) {
	synth := NewSynthesizer()
	synth.SetPolyphony(2)

	synth.NoteOn(1, 60, 100) // Middle C
	synth.NoteOn(1, 64, 100) // E
	synth.NoteOn(1, 67, 100) // G - at the limit, steals the oldest voice (60)

	synth.mu.Lock()
	activeCount := len(synth.activeNotes)
	_, has60 := synth.activeNotes[voiceKey{channel: 1, note: 60}]
	_, has67 := synth.activeNotes[voiceKey{channel: 1, note: 67}]
	synth.mu.Unlock()

	if activeCount != 2 {
		t.Errorf("Expected 2 active notes, got %d", activeCount)
	}
	if has60 {
		t.Errorf("Expected note 60 to be stolen by note 67, but it is still active")
	}
	if !has67 {
		t.Errorf("Expected newest note 67 to survive voice stealing")
	}

	synth.NoteOff(1, 64)

	synth.mu.Lock()
	activeCount = len(synth.activeNotes)
	synth.mu.Unlock()

	if activeCount != 1 {
		t.Errorf("Expected 1 active note after NoteOff, got %d", activeCount)
	}
}

func TestSynthesizerProcessBlock(t *testing.T) {
	synth := NewSynthesizer()
	buffer := make([]float32, 256)

	// Process without any notes, buffer should be empty
	synth.Process(buffer)
	for i, sample := range buffer {
		if sample != 0.0 {
			t.Fatalf("Expected buffer to be empty, but got %f at index %d", sample, i)
		}
	}

	// Process with an active note
	synth.NoteOn(1, 60, 100)
	synth.Process(buffer)

	nonZeroFound := false
	for _, sample := range buffer {
		if sample != 0.0 {
			nonZeroFound = true
			break
		}
	}

	if !nonZeroFound {
		t.Fatalf("Expected buffer to contain non-zero audio data after Process with active note")
	}
}

// Regression: activeNotes was keyed on note alone, so the same note on two
// channels shared one voice and either channel's NoteOff killed it.
func TestSynthesizer_NotesAreIsolatedPerChannel(t *testing.T) {
	synth := NewSynthesizer()
	synth.SetPolyphony(8)

	synth.NoteOn(1, 60, 100)
	synth.NoteOn(2, 60, 100)

	synth.mu.Lock()
	activeCount := len(synth.activeNotes)
	synth.mu.Unlock()
	if activeCount != 2 {
		t.Fatalf("same note on two channels: expected 2 voices, got %d", activeCount)
	}

	synth.NoteOff(1, 60)

	synth.mu.Lock()
	activeCount = len(synth.activeNotes)
	synth.mu.Unlock()
	if activeCount != 1 {
		t.Fatalf("NoteOff on channel 1 killed the channel 2 voice: expected 1 remaining, got %d", activeCount)
	}

	// The surviving voice must still be the channel-2 one.
	synth.mu.Lock()
	_, ch2Alive := synth.activeNotes[voiceKey{channel: 2, note: 60}]
	_, ch1Alive := synth.activeNotes[voiceKey{channel: 1, note: 60}]
	synth.mu.Unlock()
	if !ch2Alive || ch1Alive {
		t.Fatalf("wrong survivor after cross-channel NoteOff (ch1=%v ch2=%v)", ch1Alive, ch2Alive)
	}
}

// Regression: Process summed voices in map-range order. Go randomizes map
// iteration, and float32 addition is order-dependent, so the same chord
// could render differently run to run.
func TestSynthesizer_ProcessIsDeterministic(t *testing.T) {
	render := func() []float32 {
		synth := NewSynthesizer()
		synth.SetPolyphony(8)
		synth.NoteOn(1, 60, 100)
		synth.NoteOn(1, 64, 90)
		synth.NoteOn(1, 67, 80)
		synth.NoteOn(2, 72, 70)
		synth.NoteOn(2, 76, 60)
		buffer := make([]float32, 128)
		synth.Process(buffer)
		return buffer
	}

	a := render()
	b := render()
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("sample %d differs across identical renders (%f vs %f): voice order is nondeterministic", i, a[i], b[i])
		}
	}
}

// Voice stealing: at the polyphony limit the oldest voice (lowest birth seq)
// is evicted, never the newest, and the voice count stays exactly at the limit.
func TestSynthesizer_VoiceStealingEvictsOldest(t *testing.T) {
	synth := NewSynthesizer()
	synth.SetPolyphony(2)

	synth.NoteOn(1, 60, 100) // oldest
	synth.NoteOn(1, 64, 100)
	synth.NoteOn(1, 67, 100) // must steal 60

	synth.mu.Lock()
	activeCount := len(synth.activeNotes)
	_, has60 := synth.activeNotes[voiceKey{channel: 1, note: 60}]
	_, has64 := synth.activeNotes[voiceKey{channel: 1, note: 64}]
	_, has67 := synth.activeNotes[voiceKey{channel: 1, note: 67}]
	synth.mu.Unlock()

	if activeCount != 2 {
		t.Fatalf("expected 2 voices at the limit, got %d", activeCount)
	}
	if has60 || !has64 || !has67 {
		t.Fatalf("wrong steal victim: 60=%v 64=%v 67=%v (want 60 evicted, 64 and 67 held)", has60, has64, has67)
	}
}

// Retriggering a note that is already sounding must not steal a voice.
func TestSynthesizer_RetriggerDoesNotSteal(t *testing.T) {
	synth := NewSynthesizer()
	synth.SetPolyphony(2)

	synth.NoteOn(1, 60, 100)
	synth.NoteOn(1, 64, 100)
	synth.NoteOn(1, 60, 127) // retrigger of an existing key

	synth.mu.Lock()
	activeCount := len(synth.activeNotes)
	_, has60 := synth.activeNotes[voiceKey{channel: 1, note: 60}]
	_, has64 := synth.activeNotes[voiceKey{channel: 1, note: 64}]
	synth.mu.Unlock()

	if activeCount != 2 {
		t.Fatalf("retrigger stole a voice: expected 2, got %d", activeCount)
	}
	if !has60 || !has64 {
		t.Fatalf("retrigger dropped the wrong voice (60=%v 64=%v)", has60, has64)
	}
}

// MIDI convention: NoteOn with velocity 0 is a NoteOff.
func TestSynthesizer_VelocityZeroIsNoteOff(t *testing.T) {
	synth := NewSynthesizer()
	synth.NoteOn(1, 60, 100)

	synth.mu.Lock()
	activeCount := len(synth.activeNotes)
	synth.mu.Unlock()
	if activeCount != 1 {
		t.Fatalf("setup: expected 1 voice, got %d", activeCount)
	}

	synth.NoteOn(1, 60, 0)

	synth.mu.Lock()
	activeCount = len(synth.activeNotes)
	synth.mu.Unlock()
	if activeCount != 0 {
		t.Fatalf("velocity-0 NoteOn should act as NoteOff, got %d voices", activeCount)
	}
}

// Polyphony 0 accepts no voices (steal-from-empty would otherwise insert).
func TestSynthesizer_ZeroPolyphonyAcceptsNothing(t *testing.T) {
	synth := NewSynthesizer()
	synth.SetPolyphony(0)

	synth.NoteOn(1, 60, 100)

	synth.mu.Lock()
	activeCount := len(synth.activeNotes)
	synth.mu.Unlock()
	if activeCount != 0 {
		t.Fatalf("polyphony 0 accepted %d voice(s), expected 0", activeCount)
	}
}

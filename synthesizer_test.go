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
	synth.NoteOn(1, 67, 100) // G (should be ignored due to polyphony)

	synth.mu.Lock()
	activeCount := len(synth.activeNotes)
	synth.mu.Unlock()

	if activeCount != 2 {
		t.Errorf("Expected 2 active notes, got %d", activeCount)
	}

	synth.NoteOff(1, 60)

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

package audio

import (
	"log"
	"math"
	"sort"
	"sync"

	signal "github.com/robertpelloni/omniaudio/signal"
)

// voice is the internal per-note state held by Synthesizer. Unexported:
// no API exposes it, so it is not part of the public surface.
type voice struct {
	channel  int
	note     int
	velocity float32
	phase    float64
	// seq is the monotonic birth order used for oldest-voice stealing.
	// Unique per NoteOn, so the steal target is deterministic.
	seq uint64
}

// voiceKey identifies a voice by MIDI channel + note. Keying on note alone
// collides across channels (two channels holding the same note would share
// one voice, and either channel's NoteOff would kill it).
type voiceKey struct {
	channel int
	note    int
}

// Synthesizer is the Go-native implementation of OmniSynthesizer.
// It conforms to the AudioNode interface and manages polyphony and basic synthesis.
type Synthesizer struct {
	mu               sync.Mutex
	polyphony        int
	activeNotes      map[voiceKey]*voice
	nextSeq          uint64
	sampleRate       float64
	PolyphonyChanged *signal.Signal
}

// NewSynthesizer creates a new native Go synthesizer.
func NewSynthesizer() *Synthesizer {
	return &Synthesizer{
		polyphony:        8,
		activeNotes:      make(map[voiceKey]*voice),
		sampleRate:       44100.0,
		PolyphonyChanged: signal.NewSignal("PolyphonyChanged"),
	}
}

// Name returns the node name for the AudioGraph.
func (s *Synthesizer) Name() string {
	return "OmniSynthesizer"
}

// Polyphony returns the maximum number of concurrent voices.
func (s *Synthesizer) Polyphony() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.polyphony
}

// SetPolyphony sets the maximum number of concurrent voices and emits a signal.
func (s *Synthesizer) SetPolyphony(voices int) {
	s.mu.Lock()
	changed := false
	if s.polyphony != voices {
		s.polyphony = voices
		changed = true
		log.Printf("OmniSynthesizer Go: Polyphony set to %d", voices)
	}
	s.mu.Unlock()

	if changed {
		s.PolyphonyChanged.Emit(voices)
	}
}

// NoteOn registers a new active note on the given channel.
// At the polyphony limit the oldest voice is stolen to make room (logged).
// A zero-velocity NoteOn is a NoteOff per MIDI convention.
func (s *Synthesizer) NoteOn(channel, note, velocity int) {
	// MIDI convention: NoteOn with velocity 0 is a NoteOff.
	if velocity <= 0 {
		s.NoteOff(channel, note)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Polyphony of 0 accepts no voices (otherwise the steal-from-empty path
	// below would insert anyway).
	if s.polyphony <= 0 {
		log.Printf("OmniSynthesizer Go: Polyphony is %d, ignoring NoteON", s.polyphony)
		return
	}

	key := voiceKey{channel: channel, note: note}
	_, exists := s.activeNotes[key]

	if !exists && len(s.activeNotes) >= s.polyphony {
		// Voice stealing: drop the oldest voice (lowest birth seq) so the
		// newest note is never silently discarded at the limit.
		stealKey := s.oldestVoiceKeyLocked()
		steal := s.activeNotes[stealKey]
		delete(s.activeNotes, stealKey)
		log.Printf("OmniSynthesizer Go: Voice limit reached, stealing oldest voice (CH:%d NOTE:%d) for NOTE:%d",
			steal.channel, steal.note, note)
	}

	s.nextSeq++
	s.activeNotes[key] = &voice{
		channel:  channel,
		note:     note,
		velocity: float32(velocity) / 127.0,
		phase:    0.0,
		seq:      s.nextSeq,
	}

	// Post to the OmniAudio EventLoop so the log lands off the caller's thread.
	signal.GetEventLoop().Post(func() {
		log.Printf("OmniSynthesizer Go: Native Synthesis NoteON -> CH: %d NOTE: %d", channel, note)
	})
}

// oldestVoiceKeyLocked returns the key of the voice with the lowest birth
// seq. Caller must hold mu and there must be at least one voice.
func (s *Synthesizer) oldestVoiceKeyLocked() voiceKey {
	var oldest voiceKey
	var oldestSeq uint64
	first := true
	for k, v := range s.activeNotes {
		if first || v.seq < oldestSeq {
			oldest, oldestSeq, first = k, v.seq, false
		}
	}
	return oldest
}

// NoteOff removes the active note on the given channel.
func (s *Synthesizer) NoteOff(channel, note int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.activeNotes, voiceKey{channel: channel, note: note})

	// Post to the OmniAudio EventLoop so the log lands off the caller's thread.
	signal.GetEventLoop().Post(func() {
		log.Printf("OmniSynthesizer Go: Native Synthesis NoteOFF -> CH: %d NOTE: %d", channel, note)
	})
}

// Process generates the audio buffer for all active voices and adds it to the output.
func (s *Synthesizer) Process(buffer []float32) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.activeNotes) == 0 {
		return // Nothing to synthesize
	}

	// Snapshot voices in deterministic (channel, note) order. Ranging the map
	// directly is randomized per iteration, and float32 addition is
	// order-dependent, so the same chord would render differently run to run.
	keys := make([]voiceKey, 0, len(s.activeNotes))
	for k := range s.activeNotes {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].channel != keys[j].channel {
			return keys[i].channel < keys[j].channel
		}
		return keys[i].note < keys[j].note
	})
	voices := make([]*voice, len(keys))
	for i, k := range keys {
		voices[i] = s.activeNotes[k]
	}

	for i := 0; i < len(buffer); i++ {
		var sample float32 = 0.0

		// Render active notes as sine waves
		for _, voice := range voices {
			freq := 440.0 * math.Pow(2.0, float64(voice.note-69)/12.0)
			sample += voice.velocity * float32(math.Sin(2.0*math.Pi*voice.phase))
			voice.phase += freq / s.sampleRate
			if voice.phase > 1.0 {
				voice.phase -= 1.0
			}
		}

		// Add to buffer (mix with existing audio)
		buffer[i] += sample

	}
}

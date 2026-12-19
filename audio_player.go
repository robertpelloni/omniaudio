package audio

import (
	"log"
	"sync"

	signal "github.com/robertpelloni/omniaudio/signal"
)

type AudioPlayer struct {
	mu        sync.Mutex
	source    string
	isPlaying bool

	SourceChanged    *signal.Signal
	IsPlayingChanged *signal.Signal
}

var (
	playerInstance *AudioPlayer
	playerOnce     sync.Once
)

func GetAudioPlayer() *AudioPlayer {
	playerOnce.Do(func() {
		playerInstance = &AudioPlayer{
			SourceChanged:    signal.NewSignal("SourceChanged"),
			IsPlayingChanged: signal.NewSignal("IsPlayingChanged"),
		}
	})
	return playerInstance
}

func (ap *AudioPlayer) Source() string {
	ap.mu.Lock()
	defer ap.mu.Unlock()
	return ap.source
}

func (ap *AudioPlayer) SetSource(path string) {
	ap.mu.Lock()
	changed := false
	if ap.source != path {
		ap.source = path
		changed = true
		// Path is stored only; no file is opened or decoded yet (see TODO.md).
		log.Printf("OmniAudioPlayer Go: Source set -> %s (path recorded, not decoded)", path)
	}
	ap.mu.Unlock()

	if changed {
		ap.SourceChanged.Emit(path)
	}
}

func (ap *AudioPlayer) IsPlaying() bool {
	ap.mu.Lock()
	defer ap.mu.Unlock()
	return ap.isPlaying
}

func (ap *AudioPlayer) Play() {
	ap.mu.Lock()
	if !ap.isPlaying {
		ap.isPlaying = true
		ap.mu.Unlock()
		log.Println("OmniAudioPlayer Go: Play state on (no output device attached; Process is still a no-op).")
		ap.IsPlayingChanged.Emit(true)
	} else {
		ap.mu.Unlock()
	}
}

func (ap *AudioPlayer) Stop() {
	ap.mu.Lock()
	if ap.isPlaying {
		ap.isPlaying = false
		ap.mu.Unlock()
		log.Println("OmniAudioPlayer Go: Audio stream stopped.")
		ap.IsPlayingChanged.Emit(false)
	} else {
		ap.mu.Unlock()
	}
}

func (ap *AudioPlayer) Process(buffer []float32) {
	ap.mu.Lock()
	defer ap.mu.Unlock()
	if !ap.isPlaying {
		return
	}
	// Processing logic goes here in future when reading from file
}

func (ap *AudioPlayer) Name() string {
	return "OmniAudioPlayer"
}

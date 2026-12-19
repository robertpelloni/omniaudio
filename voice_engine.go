package audio

import (
	"log"
	"sync"
)

type VoiceEngine struct {
	mu          sync.Mutex
	IsListening bool
	audioBuffer []byte
}

var (
	voiceInstance *VoiceEngine
	voiceOnce     sync.Once
)

func GetVoiceEngine() *VoiceEngine {
	voiceOnce.Do(func() {
		voiceInstance = &VoiceEngine{}
	})
	return voiceInstance
}

// StartListening arms the capture buffer. No microphone is opened; callers
// must push PCM bytes via PushData (see TODO.md).
func (ve *VoiceEngine) StartListening() {
	ve.mu.Lock()
	defer ve.mu.Unlock()
	ve.IsListening = true
	ve.audioBuffer = make([]byte, 0)
	log.Println("OmniVoice Go: Listening armed (buffer only; no capture device).")
}

// StopListening flushes the Go buffer and prepares for STT dispatch.
func (ve *VoiceEngine) StopListening() []byte {
	ve.mu.Lock()
	defer ve.mu.Unlock()
	ve.IsListening = false
	buf := ve.audioBuffer
	ve.audioBuffer = nil
	log.Printf("OmniVoice Go: Captured %d bytes of PCM data.", len(buf))
	return buf
}

// PushData appends caller-supplied PCM bytes while listening.
func (ve *VoiceEngine) PushData(data []byte) {
	ve.mu.Lock()
	defer ve.mu.Unlock()
	if ve.IsListening {
		ve.audioBuffer = append(ve.audioBuffer, data...)
	}
}

package audio

import (
	"log"
	"sync"
	signal "github.com/robertpelloni/omniaudio/signal"
)

type SpatialAudio struct {
	mu          sync.Mutex
	screenWidth float64

	PlayClick        *signal.Signal
	PlayNotification *signal.Signal
}

var (
	spatialInstance *SpatialAudio
	spatialOnce     sync.Once
)

func GetSpatialAudio() *SpatialAudio {
	spatialOnce.Do(func() {
		spatialInstance = &SpatialAudio{
			screenWidth:      1920.0, // Default fallback
			PlayClick:        signal.NewSignal("PlaySpatialClick"),
			PlayNotification: signal.NewSignal("PlaySpatialNotification"),
		}
	})
	return spatialInstance
}

func (sa *SpatialAudio) SetScreenWidth(width float64) {
	sa.mu.Lock()
	defer sa.mu.Unlock()
	sa.screenWidth = width
}

// CalculatePan maps a horizontal screen coordinate to a stereo pan value.
// Pan is purely horizontal: 0 -> -1.0 (left), screenWidth -> 1.0 (right).
func (sa *SpatialAudio) CalculatePan(x float64) float32 {
	sa.mu.Lock()
	defer sa.mu.Unlock()

	if sa.screenWidth <= 0 {
		return 0.0
	}
	// Map 0 -> -1.0 (Left), screenWidth -> 1.0 (Right)
	return float32((x / sa.screenWidth) * 2.0 - 1.0)
}

func (sa *SpatialAudio) PlaySpatialClick(deviceId string, x float64, volume float64) {
	pan := sa.CalculatePan(x)
	log.Printf("OmniSpatialAudio Go: Click intent for %s at Pan: %f (signal only; no output device attached)", deviceId, pan)

	// Dispatch via unified EventLoop
	sa.PlayClick.Emit(deviceId, pan, volume)
}

func (sa *SpatialAudio) PlaySpatialNotification(deviceId string, x float64, soundPath string) {
	pan := sa.CalculatePan(x)
	log.Printf("OmniSpatialAudio Go: Notification intent %s for %s at Pan: %f (signal only; no output device attached)", soundPath, deviceId, pan)

	// Dispatch via unified EventLoop
	sa.PlayNotification.Emit(deviceId, soundPath, pan)
}

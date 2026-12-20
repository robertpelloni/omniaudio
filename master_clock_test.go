package audio

import (
	signal "github.com/robertpelloni/omniaudio/signal"
	"sync"
	"testing"
	"time"
)

func TestMasterClockEventLoopIntegration(t *testing.T) {
	// Initialize UI EventLoop
	el := signal.GetEventLoop()
	go el.Run()
	defer el.Stop()

	mc := GetMasterClock()

	// Reset signals and singleton state to prevent pollution across runs
	// (go test -count=N). SetBpm/Start only emit on change, so leftover
	// BPM/running state from a previous run would make this test time out.
	mc.mu.Lock()
	mc.BPM = 0
	mc.IsRunning = false
	mc.mu.Unlock()
	mc.BpmChanged = signal.NewSignal("BpmChanged")
	mc.IsRunningChanged = signal.NewSignal("IsRunningChanged")
	mc.Beat = signal.NewSignal("Beat")
	mc.SixteenthStep = signal.NewSignal("SixteenthStep")

	var wg sync.WaitGroup
	wg.Add(3)

	bpmChangedReceived := false
	isRunningStartedReceived := false
	sixteenthStepReceived := false

	mc.BpmChanged.Connect(func(args ...interface{}) {
		defer wg.Done()
		bpmChangedReceived = true
	})

	var isRunningOnce sync.Once
	mc.IsRunningChanged.Connect(func(args ...interface{}) {
		if len(args) > 0 {
			if isRunning, ok := args[0].(bool); ok && isRunning {
				isRunningOnce.Do(func() {
					defer wg.Done()
					isRunningStartedReceived = true
				})
			}
		}
	})

	var sixteenthStepOnce sync.Once
	mc.SixteenthStep.Connect(func(args ...interface{}) {
		sixteenthStepOnce.Do(func() {
			defer wg.Done()
			sixteenthStepReceived = true
		})
	})

	mc.SetBpm(140.0)
	mc.Start()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		mc.Stop()
		if !bpmChangedReceived {
			t.Error("Expected BpmChanged signal to be processed by EventLoop")
		}
		if !isRunningStartedReceived {
			t.Error("Expected IsRunningChanged signal to be processed by EventLoop")
		}
		if !sixteenthStepReceived {
			t.Error("Expected SixteenthStep signal to be processed by EventLoop")
		}
	case <-time.After(3 * time.Second):
		mc.Stop()
		t.Fatal("Timeout waiting for MasterClock signals via EventLoop")
	}
}

func TestMasterClockReset(t *testing.T) {
	mc := GetMasterClock()

	// Reset is currently a no-op placeholder (timing state lives in the
	// Start goroutine's locals). Contract: safe to call, changes nothing.
	mc.mu.Lock()
	mc.BPM = 120.0
	mc.IsRunning = false
	mc.mu.Unlock()

	mc.Reset()

	mc.mu.Lock()
	bpm, running := mc.BPM, mc.IsRunning
	mc.mu.Unlock()
	if bpm != 120.0 {
		t.Errorf("Reset changed BPM: got %f", bpm)
	}
	if running {
		t.Error("Reset unexpectedly marked the clock as running")
	}
}

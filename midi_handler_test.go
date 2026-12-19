package audio

import (
	"sync"
	"testing"
	"time"

	signal "github.com/robertpelloni/omniaudio/signal"
)

func TestMidiHandlerEventLoopIntegration(t *testing.T) {
	el := signal.GetEventLoop()
	go el.Run()
	defer el.Stop()

	mh := GetMidiHandler()

	// Reset signals and singleton state to prevent pollution across runs
	// (go test -count=N). SetCurrentDevice only emits on change, so leftover
	// device state from a previous run would make this test time out.
	mh.mu.Lock()
	mh.currentDevice = "None"
	mh.mu.Unlock()
	mh.CurrentDeviceChanged = signal.NewSignal("CurrentDeviceChanged")
	mh.NoteReceived = signal.NewSignal("NoteReceived")

	var wg sync.WaitGroup
	wg.Add(1)

	var emittedDevice string
	var once sync.Once
	deviceChangedReceived := false

	mh.CurrentDeviceChanged.Connect(func(args ...interface{}) {
		once.Do(func() {
			// Capture the emitted value before wg.Done(): Done() must be the
			// last shared-state write so Wait() synchronizes the reader.
			defer wg.Done()
			deviceChangedReceived = true
			if len(args) > 0 {
				if v, ok := args[0].(string); ok {
					emittedDevice = v
				}
			}
		})
	})

	mh.SetCurrentDevice("Virtual MIDI 1")

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		if !deviceChangedReceived {
			t.Fatal("Expected CurrentDeviceChanged signal to be dispatched via EventLoop")
		}
		if emittedDevice != "Virtual MIDI 1" {
			t.Errorf("Expected emitted device Virtual MIDI 1, got %s", emittedDevice)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Timeout waiting for MidiHandler signals via EventLoop")
	}

	if mh.CurrentDevice() != "Virtual MIDI 1" {
		t.Errorf("expected CurrentDevice 'Virtual MIDI 1', got %q", mh.CurrentDevice())
	}

	devs := mh.GetAvailableMidiDevices()
	if len(devs) == 0 {
		t.Errorf("expected available midi devices, got %v", devs)
	}

	// Verify NoteOn and NoteOff routing with valid device and with None
	mh.SendNoteOn(1, 60, 100)
	mh.SendNoteOff(1, 60)

	mh.SetCurrentDevice("None")
	mh.SendNoteOn(1, 60, 100)
	mh.SendNoteOff(1, 60)
}

package signal

import (
	"sync"
	"testing"
	"time"
)

func TestSignalEmission(t *testing.T) {
	sig := NewSignal("TestSignal")
	el := GetEventLoop()

	// Emit posts to the global EventLoop; the loop must be running for the
	// slot to execute. Start it here so this test is self-contained.
	go el.Run()
	defer el.Stop()

	var wg sync.WaitGroup
	receivedVal := 0

	wg.Add(1)
	sig.Connect(func(args ...interface{}) {
		defer wg.Done()
		if len(args) > 0 {
			if val, ok := args[0].(int); ok {
				receivedVal = val
			}
		}
	})

	sig.Emit(42)

	// Wait for the async slot to complete
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		if receivedVal != 42 {
			t.Errorf("Expected to receive 42, got %d", receivedVal)
		}
	case <-time.After(time.Second):
		t.Fatal("Timeout waiting for signal emission")
	}
}

func TestSignalEventLoopEmission(t *testing.T) {
	sig := NewSignal("EventLoopSignal")
	el := GetEventLoop()

	// Start the event loop
	go el.Run()
	defer el.Stop()
	defer el.Stop()

	var wg sync.WaitGroup
	receivedVal := 0

	wg.Add(1)
	sig.Connect(func(args ...interface{}) {
		defer wg.Done()
		if len(args) > 0 {
			if val, ok := args[0].(int); ok {
				receivedVal = val
			}
		}
	})

	sig.Emit(100)

	// Wait for the async slot to complete via EventLoop
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		if receivedVal != 100 {
			t.Errorf("Expected to receive 100, got %d", receivedVal)
		}
	case <-time.After(time.Second):
		t.Fatal("Timeout waiting for signal emission via EventLoop")
	}
}

func TestSignalDisconnect(t *testing.T) {
	sig := NewSignal("DisconnectTest")
	el := GetEventLoop()

	// Emit posts to the global EventLoop; the loop must be running.
	go el.Run()
	defer el.Stop()

	calls := make(chan int, 10)

	idA := sig.Connect(func(args ...interface{}) {
		calls <- 1
	})
	idB := sig.Connect(func(args ...interface{}) {
		calls <- 2
	})

	// Disconnect A: B must still fire, A must not.
	if !sig.Disconnect(idA) {
		t.Fatal("Disconnect(idA) returned false for a live listener")
	}
	if sig.Disconnect(idA) {
		t.Fatal("Disconnect(idA) second call returned true; should be a no-op")
	}

	sig.Emit()

	// Drain: only one callback (B=2) should arrive.
	got := make([]int, 0, 4)
	timeout := time.After(1 * time.Second)
	for {
		select {
		case v := <-calls:
			got = append(got, v)
			if len(got) >= 4 {
				goto done
			}
		case <-timeout:
			goto done
		}
	}
done:
	if len(got) != 1 || got[0] != 2 {
		t.Fatalf("Expected exactly one callback (idB=2), got %v", got)
	}

	// Disconnect B as well; a further emit must reach nobody.
	if !sig.Disconnect(idB) {
		t.Fatal("Disconnect(idB) returned false for a live listener")
	}
	sig.Emit()
	select {
	case v := <-calls:
		t.Fatalf("Unexpected callback %d after all listeners disconnected", v)
	case <-time.After(200 * time.Millisecond):
		// expected: silence
	}
}

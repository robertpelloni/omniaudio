package signal

import (
	"sync"
	"testing"
	"time"
)

func TestEventLoopSynchronization(t *testing.T) {
	el := GetEventLoop()

	// Start the event loop in a goroutine
	go el.Run()

	var wg sync.WaitGroup
	wg.Add(3)

	var results []string
	var mu sync.Mutex

	// Post tasks simulating events from different sub-frameworks
	el.Post(func() {
		mu.Lock()
		results = append(results, "GTK Event")
		mu.Unlock()
		wg.Done()
	})

	el.Post(func() {
		mu.Lock()
		results = append(results, "JUCE Event")
		mu.Unlock()
		wg.Done()
	})

	el.Post(func() {
		mu.Lock()
		results = append(results, "U++ Event")
		mu.Unlock()
		wg.Done()
	})

	// Wait with timeout to ensure events are processed
	c := make(chan struct{})
	go func() {
		wg.Wait()
		close(c)
	}()

	select {
	case <-c:
		// success
	case <-time.After(1 * time.Second):
		t.Fatalf("EventLoop processing timed out")
	}

	mu.Lock()
	defer mu.Unlock()
	if len(results) != 3 {
		t.Fatalf("Expected 3 events processed, got %d", len(results))
	}
}

func TestEventLoopStopWaitsForRunExit(t *testing.T) {
	el := GetEventLoop()

	// Stop any loop left running by a previous test in this package.
	el.Stop()

	go el.Run()

	// Post a task that outlives the Stop call so we can observe whether
	// Stop waits for the loop goroutine to finish its batch and exit.
	taskDone := make(chan struct{})
	el.Post(func() {
		time.Sleep(50 * time.Millisecond)
		close(taskDone)
	})

	// Let the task start executing before requesting stop.
	time.Sleep(10 * time.Millisecond)

	el.Stop()

	// If Stop returned before Run drained its batch and exited, taskDone
	// would still be open here.
	select {
	case <-taskDone:
		// Stop waited for in-flight work � the serialization contract holds.
	default:
		t.Fatal("Stop returned before the in-flight task completed; a zombie Run goroutine could overlap a restart")
	}

	// A restart after a clean stop must actually run (not no-op on a
	// stale running flag).
	restartRan := make(chan struct{})
	el.Post(func() { close(restartRan) })
	go el.Run()
	defer el.Stop()

	select {
	case <-restartRan:
	case <-time.After(1 * time.Second):
		t.Fatal("Restarted EventLoop did not process a posted task")
	}
}

package audio

import (
	"testing"

	signal "github.com/robertpelloni/omniaudio/signal"
)

func TestAudioGraph_StartStop(t *testing.T) {
	ag := GetAudioGraph()

	if ag.isRunning {
		t.Errorf("Expected AudioGraph to initially not be running")
	}

	ag.Start()
	if !ag.isRunning {
		t.Errorf("Expected AudioGraph to be running after Start()")
	}

	// Double start should be a no-op
	ag.Start()
	if !ag.isRunning {
		t.Errorf("Expected AudioGraph to remain running")
	}

	ag.Stop()
	if ag.isRunning {
		t.Errorf("Expected AudioGraph to not be running after Stop()")
	}

	// Double stop should be a no-op
	ag.Stop()
	if ag.isRunning {
		t.Errorf("Expected AudioGraph to remain not running")
	}
}

// newTestGraph builds a fresh AudioGraph so these tests do not share the
// process-wide singleton's node/link maps.
func newTestGraph() *AudioGraph {
	return &AudioGraph{
		nodes:             make(map[string]AudioNode),
		links:             make(map[string][]string),
		GraphChanged:      signal.NewSignal("GraphChanged"),
		ProcessingStarted: signal.NewSignal("ProcessingStarted"),
		ProcessingStopped: signal.NewSignal("ProcessingStopped"),
	}
}

func TestAudioGraphConnectErrors(t *testing.T) {
	ag := newTestGraph()
	ag.AddNode(&MeshAudioNode{PeerID: "a"})

	// Missing source node.
	if err := ag.Connect("nope", "RemotePeer-a"); err == nil {
		t.Error("Connect with missing source should return an error")
	}
	// Missing destination node.
	if err := ag.Connect("RemotePeer-a", "nope"); err == nil {
		t.Error("Connect with missing destination should return an error")
	}
	// Both present succeeds.
	if err := ag.Connect("RemotePeer-a", "RemotePeer-a"); err != nil {
		t.Errorf("Connect with valid nodes should succeed: %v", err)
	}
}

func TestAudioGraphProcessOrderCycle(t *testing.T) {
	ag := newTestGraph()
	ag.AddNode(&MeshAudioNode{PeerID: "a"})
	ag.AddNode(&MeshAudioNode{PeerID: "b"})
	// Cycle a -> b -> a: Kahn's never finishes, fallback must emit both.
	ag.links["RemotePeer-a"] = []string{"RemotePeer-b"}
	ag.links["RemotePeer-b"] = []string{"RemotePeer-a"}

	order := ag.processOrder()
	if len(order) != 2 {
		t.Fatalf("Cycle fallback should emit all nodes, got %v", order)
	}
	seen := map[string]bool{}
	for _, n := range order {
		seen[n] = true
	}
	if !seen["RemotePeer-a"] || !seen["RemotePeer-b"] {
		t.Errorf("Cycle fallback dropped a node: %v", order)
	}
}

func TestAudioGraphProcessOrderOrphansAndStaleLinks(t *testing.T) {
	ag := newTestGraph()
	ag.AddNode(&MeshAudioNode{PeerID: "a"})
	ag.AddNode(&MeshAudioNode{PeerID: "orphan"})
	// Stale link: source and destination that are not in nodes.
	ag.links["ghost-src"] = []string{"ghost-dst", "RemotePeer-a"}
	// Valid link that cannot reach the orphan.
	ag.links["RemotePeer-a"] = []string{"ghost-dst"}

	order := ag.processOrder()
	if len(order) != 2 {
		t.Fatalf("Expected 2 live nodes, got %v", order)
	}
	seen := map[string]bool{}
	for _, n := range order {
		seen[n] = true
	}
	if !seen["RemotePeer-a"] || !seen["RemotePeer-orphan"] {
		t.Errorf("Stale/orphan handling dropped a live node: %v", order)
	}
}

package audio

import (
	"testing"
)

func TestMeshAudioNodeName(t *testing.T) {
	n := &MeshAudioNode{PeerID: "peer_42"}
	if got := n.Name(); got != "RemotePeer-peer_42" {
		t.Errorf("Name() = %q, want %q", got, "RemotePeer-peer_42")
	}
}

func TestMeshAudioNodeProcess(t *testing.T) {
	n := &MeshAudioNode{PeerID: "peer_1"}
	// Process is an intentional no-op (remote PCM reassembly not implemented).
	// Contract: must accept a buffer without panicking.
	n.Process([]float32{0.1, -0.2, 0.3})
}

func TestSyncVoiceToGraph(t *testing.T) {
	SyncVoiceToGraph()

	graph := GetAudioGraph()
	graph.mu.RLock()
	defer graph.mu.RUnlock()

	node, exists := graph.nodes["RemotePeer-peer_1"]
	if !exists {
		t.Fatal("SyncVoiceToGraph did not register RemotePeer-peer_1")
	}
	if _, ok := node.(*MeshAudioNode); !ok {
		t.Errorf("RemotePeer-peer_1 is %T, want *MeshAudioNode", node)
	}
}

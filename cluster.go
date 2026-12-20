package audio

import (
	"log"
	net "github.com/robertpelloni/omnimesh"
)

type DSPTask struct {
	NodeID string
	Buffer []float32
}

// DistributeDSPTask hands a heavy audio node to the mesh Broadcast fan-out.
// Delivery is best-effort: Broadcast writes only to currently connected peers,
// so with zero peers the payload is dropped (logged as such below).
func DistributeDSPTask(nodeID string, buffer []float32) {
	mesh := net.GetMeshNode()
	payload := map[string]interface{}{
		"type":    "dsp_offload",
		"node_id": nodeID,
		"data":    buffer,
	}
	peers := mesh.PeerCount()
	mesh.Broadcast(payload)
	log.Printf("OMNIAUDIO Go: DSP Task [%s] handed to Mesh Broadcast (%d peer(s); dropped if 0).", nodeID, peers)
}

// HandleRemoteDSP handles an incoming task from a struggling peer.
func HandleRemoteDSP(peerID, nodeID string, buffer []float32) {
	log.Printf("OMNIAUDIO Go: Processing remote DSP task for %s", peerID)
	// Process natively using local Go AudioGraph.
	GetAudioGraph().ProcessBlock(buffer)

	// Send back to the original peer (best-effort; same drop-if-0 semantics).
	net.GetMeshNode().Broadcast(map[string]interface{}{
		"type":    "dsp_result",
		"node_id": nodeID,
		"data":    buffer,
	})
}

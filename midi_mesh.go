package audio

import (
	"log"
	net "github.com/robertpelloni/omnimesh"
)

type MidiCommand struct {
	Type     string `json:"type"`
	Channel  int    `json:"channel"`
	Note     int    `json:"note"`
	Velocity int    `json:"velocity"`
}

// BroadcastMidiEvent publishes a note event to the Go mesh.
func BroadcastMidiEvent(cmd MidiCommand) {
	mesh := net.GetMeshNode()
	payload := map[string]interface{}{
		"type":     "midi_event",
		"m_type":   cmd.Type,
		"channel":  cmd.Channel,
		"note":     cmd.Note,
		"velocity": cmd.Velocity,
	}
	mesh.Broadcast(payload)
	log.Printf("OMNIMIDI Go: Local NoteOn broadcasted Note:%d", cmd.Note)
}

// HandleRemoteMidi logs a peer's note event. Local synthesizer dispatch is
// not wired yet (see TODO.md).
func HandleRemoteMidi(peerID string, cmd MidiCommand) {
	log.Printf("OMNIMIDI Go: Received remote MIDI from %s - Note:%d", peerID, cmd.Note)
}

package models

import "time"

// CaptionEvent represents a caption line produced from audio
// JSON-serializable for Kafka and logs
type CaptionEvent struct {
    RoomID      string    `json:"room_id"`
    Participant string    `json:"participant"`
    Text        string    `json:"text"`
    Language    string    `json:"language"`
    Timestamp   time.Time `json:"timestamp"`
}

// SignalingMessage models Offer/Answer/ICE messages over WS
// Type can be: "offer", "answer", "ice"
// Payload is the raw message body
type SignalingMessage struct {
    Type    string                 `json:"type"`
    RoomID  string                 `json:"room_id"`
    Sender  string                 `json:"sender"`
    Payload map[string]interface{} `json:"payload"`
}

// RoomParticipant represents a participant in a room
// ID is a unique identifier per connection/user
// IsHost marks the owner
// ConnID is optional runtime identifier for in-memory maps
type RoomParticipant struct {
    ID     string `json:"id"`
    RoomID string `json:"room_id"`
    IsHost bool   `json:"is_host"`
    ConnID string `json:"conn_id,omitempty"`
}

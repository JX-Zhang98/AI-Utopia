package protocol

import "encoding/json"

type MessageType string

const (
	MessageTypeActionProposal MessageType = "ACTION_PROPOSAL"
	MessageTypeActionResult   MessageType = "ACTION_RESULT"
	MessageTypeInfoBroadcast  MessageType = "INFO_BROADCAST"
)

type ActionIntent string

const (
	IntentFarm      ActionIntent = "FARM"
	IntentHeal      ActionIntent = "HEAL"
	IntentTradeFood ActionIntent = "TRADE_FOOD"
	IntentTellStory ActionIntent = "TELL_STORY"
	IntentStealFood ActionIntent = "STEAL_FOOD"
	IntentRest      ActionIntent = "REST"
	IntentNoop      ActionIntent = "NOOP"
)

type Message struct {
	ID      string          `json:"id"`
	Day     int             `json:"day"`
	From    string          `json:"from"`
	To      string          `json:"to"`
	Type    MessageType     `json:"type"`
	Intent  ActionIntent    `json:"intent"`
	Payload json.RawMessage `json:"payload"`
}

type ActionPayload struct {
	TargetID   string `json:"target_id,omitempty"`
	Food       int    `json:"food,omitempty"`
	Gold       int    `json:"gold,omitempty"`
	Hours      int    `json:"hours,omitempty"`
	Confidence int    `json:"confidence,omitempty"`
	Reason     string `json:"reason,omitempty"`
}

type ResultPayload struct {
	Accepted bool   `json:"accepted"`
	Reason   string `json:"reason"`
}

func EncodePayload(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

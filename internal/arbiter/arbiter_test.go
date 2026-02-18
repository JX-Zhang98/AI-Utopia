package arbiter

import (
	"testing"

	"ai-utopia/internal/protocol"
	"ai-utopia/internal/world"
)

func TestEvaluateTradeFood(t *testing.T) {
	state := &world.WorldState{
		DayIndex: 1,
		Date:     world.GameDate{Year: 1, Month: 1, Day: 1},
		Residents: map[string]*world.Resident{
			"buyer":  {ID: "buyer", Name: "Buyer", Food: 0, Gold: 5, Alive: true, Stats: world.Stats{Health: 80, Energy: 80}},
			"seller": {ID: "seller", Name: "Seller", Food: 3, Gold: 1, Alive: true, Stats: world.Stats{Health: 80, Energy: 80}},
		},
	}

	msg := protocol.Message{
		ID:     "m1",
		Day:    1,
		From:   "buyer",
		To:     "world_manager",
		Type:   protocol.MessageTypeActionProposal,
		Intent: protocol.IntentTradeFood,
		Payload: protocol.EncodePayload(protocol.ActionPayload{
			TargetID: "seller",
			Food:     1,
			Gold:     2,
		}),
	}

	out := New().Evaluate(state, msg)
	if len(out.Changes) == 0 {
		t.Fatalf("expected changes, got none")
	}
	if state.Residents["buyer"].Food != 1 || state.Residents["buyer"].Gold != 3 {
		t.Fatalf("unexpected buyer state: %+v", state.Residents["buyer"])
	}
	if state.Residents["seller"].Food != 2 || state.Residents["seller"].Gold != 3 {
		t.Fatalf("unexpected seller state: %+v", state.Residents["seller"])
	}
}

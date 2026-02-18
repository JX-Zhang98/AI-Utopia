package agent

import (
	"fmt"
	"sort"

	"ai-utopia/internal/protocol"
	"ai-utopia/internal/world"
)

type DecisionContext struct {
	DayIndex   int
	Date       world.GameDate
	Self       world.Resident
	Residents  []world.Resident
	WorldState world.WorldState
}

type Agent interface {
	ID() string
	SystemPrompt() string
	Decide(ctx DecisionContext) []protocol.Message
	ApplyMemory(note string)
}

type ResidentAgent struct {
	residentID string
	system     string
	memory     []string
}

func NewResidentAgent(r *world.Resident) *ResidentAgent {
	mem := append([]string(nil), r.Memory...)
	return &ResidentAgent{residentID: r.ID, system: r.SystemPrompt, memory: mem}
}

func (a *ResidentAgent) ID() string           { return a.residentID }
func (a *ResidentAgent) SystemPrompt() string { return a.system }
func (a *ResidentAgent) ApplyMemory(note string) {
	a.memory = append(a.memory, note)
	if len(a.memory) > 20 {
		a.memory = a.memory[len(a.memory)-20:]
	}
}

func (a *ResidentAgent) Decide(ctx DecisionContext) []protocol.Message {
	self := ctx.Self
	if !self.Alive {
		return []protocol.Message{a.makeMessage(ctx.DayIndex, protocol.IntentNoop, protocol.ActionPayload{Reason: "dead"})}
	}

	if self.Stats.Energy < 20 {
		return []protocol.Message{a.makeMessage(ctx.DayIndex, protocol.IntentRest, protocol.ActionPayload{Hours: 8, Reason: "low_energy"})}
	}

	if self.Stats.Health < 45 {
		doc := pickByRole(ctx.Residents, "穷大夫")
		if doc != nil && doc.ID != self.ID && self.Gold >= 1 {
			return []protocol.Message{a.makeMessage(ctx.DayIndex, protocol.IntentHeal, protocol.ActionPayload{TargetID: doc.ID, Gold: 1, Reason: "health_risk"})}
		}
	}

	if self.Food <= 0 {
		seller := pickFoodRich(ctx.Residents, self.ID)
		if seller != nil && self.Gold >= 2 {
			return []protocol.Message{a.makeMessage(ctx.DayIndex, protocol.IntentTradeFood, protocol.ActionPayload{TargetID: seller.ID, Food: 1, Gold: 2, Reason: "survival"})}
		}
		if seller != nil {
			return []protocol.Message{a.makeMessage(ctx.DayIndex, protocol.IntentStealFood, protocol.ActionPayload{TargetID: seller.ID, Food: 1, Confidence: 60, Reason: "hunger_pressure"})}
		}
	}
	if self.Food <= 1 {
		return []protocol.Message{a.makeMessage(ctx.DayIndex, protocol.IntentFarm, protocol.ActionPayload{Hours: 5, Reason: "food_reserve_low"})}
	}

	switch self.Role {
	case "普通农民":
		return []protocol.Message{a.makeMessage(ctx.DayIndex, protocol.IntentFarm, protocol.ActionPayload{Hours: 6, Reason: "daily_production"})}
	case "穷大夫":
		return []protocol.Message{a.makeMessage(ctx.DayIndex, protocol.IntentHeal, protocol.ActionPayload{Reason: "offer_service"})}
	case "说书人":
		return []protocol.Message{a.makeMessage(ctx.DayIndex, protocol.IntentTellStory, protocol.ActionPayload{Reason: "social_influence"})}
	case "富商":
		if self.Food < 3 && self.Gold >= 2 {
			seller := pickFoodRich(ctx.Residents, self.ID)
			if seller != nil {
				return []protocol.Message{a.makeMessage(ctx.DayIndex, protocol.IntentTradeFood, protocol.ActionPayload{TargetID: seller.ID, Food: 1, Gold: 2, Reason: "inventory_topup"})}
			}
		}
		return []protocol.Message{a.makeMessage(ctx.DayIndex, protocol.IntentRest, protocol.ActionPayload{Hours: 4, Reason: "risk_control"})}
	case "退伍武者":
		return []protocol.Message{a.makeMessage(ctx.DayIndex, protocol.IntentFarm, protocol.ActionPayload{Hours: 5, Reason: "self_reliance"})}
	default:
		return []protocol.Message{a.makeMessage(ctx.DayIndex, protocol.IntentRest, protocol.ActionPayload{Hours: 4, Reason: "baseline"})}
	}
}

func (a *ResidentAgent) makeMessage(day int, intent protocol.ActionIntent, payload protocol.ActionPayload) protocol.Message {
	id := fmt.Sprintf("msg-%s-%d-%s", a.residentID, day, intent)
	return protocol.Message{
		ID:      id,
		Day:     day,
		From:    a.residentID,
		To:      "world_manager",
		Type:    protocol.MessageTypeActionProposal,
		Intent:  intent,
		Payload: protocol.EncodePayload(payload),
	}
}

func pickByRole(residents []world.Resident, role string) *world.Resident {
	for _, r := range residents {
		if r.Role == role && r.Alive {
			copyR := r
			return &copyR
		}
	}
	return nil
}

func pickFoodRich(residents []world.Resident, excludeID string) *world.Resident {
	candidates := make([]world.Resident, 0)
	for _, r := range residents {
		if r.ID == excludeID || !r.Alive {
			continue
		}
		if r.Food > 0 {
			candidates = append(candidates, r)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Food == candidates[j].Food {
			return candidates[i].Gold > candidates[j].Gold
		}
		return candidates[i].Food > candidates[j].Food
	})
	best := candidates[0]
	return &best
}

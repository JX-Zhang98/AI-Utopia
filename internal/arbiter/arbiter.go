package arbiter

import (
	"encoding/json"
	"fmt"
	"hash/fnv"

	"ai-utopia/internal/protocol"
	"ai-utopia/internal/world"
)

type ActionOutcome struct {
	Result  protocol.Message
	Events  []world.WorldEvent
	Changes []world.WorldChange
}

type Arbiter struct{}

func New() *Arbiter { return &Arbiter{} }

func (a *Arbiter) Evaluate(state *world.WorldState, msg protocol.Message) ActionOutcome {
	res := protocol.ResultPayload{Accepted: false, Reason: "invalid_message"}
	out := ActionOutcome{
		Result: protocol.Message{
			ID:     fmt.Sprintf("result-%s", msg.ID),
			Day:    state.DayIndex,
			From:   "arbiter",
			To:     msg.From,
			Type:   protocol.MessageTypeActionResult,
			Intent: msg.Intent,
		},
	}

	actor, ok := state.Residents[msg.From]
	if !ok || !actor.Alive {
		res.Reason = "actor_not_alive"
		out.Result.Payload = protocol.EncodePayload(res)
		return out
	}

	var payload protocol.ActionPayload
	if len(msg.Payload) > 0 {
		if err := json.Unmarshal(msg.Payload, &payload); err != nil {
			res.Reason = "bad_payload"
			out.Result.Payload = protocol.EncodePayload(res)
			return out
		}
	}

	switch msg.Intent {
	case protocol.IntentFarm:
		gain := 1 + actor.Skills["农耕"]/2
		if state.Date.Season() == world.Winter {
			gain = max(0, gain-1)
		}
		beforeFood := actor.Food
		beforeEnergy := actor.Stats.Energy
		actor.Food += gain
		actor.Stats.Energy = max(0, actor.Stats.Energy-25)
		out.Changes = append(out.Changes,
			change(state, actor.ID, "food", beforeFood, actor.Food, "farm_production"),
			change(state, actor.ID, "energy", beforeEnergy, actor.Stats.Energy, "farm_fatigue"),
		)
		out.Events = append(out.Events, world.WorldEvent{DayIndex: state.DayIndex, Kind: "work", Summary: fmt.Sprintf("%s 劳作产出食物 +%d", actor.Name, gain)})
		res = protocol.ResultPayload{Accepted: true, Reason: "farm_done"}

	case protocol.IntentTradeFood:
		target, ok := state.Residents[payload.TargetID]
		if !ok || !target.Alive {
			res.Reason = "target_unavailable"
			break
		}
		if payload.Food <= 0 || payload.Gold <= 0 {
			res.Reason = "bad_trade_amount"
			break
		}
		if target.Food < payload.Food || actor.Gold < payload.Gold {
			res.Reason = "insufficient_resource"
			break
		}
		bf1, bg1 := actor.Food, actor.Gold
		bf2, bg2 := target.Food, target.Gold
		actor.Food += payload.Food
		actor.Gold -= payload.Gold
		target.Food -= payload.Food
		target.Gold += payload.Gold
		out.Changes = append(out.Changes,
			change(state, actor.ID, "food", bf1, actor.Food, "buy_food"),
			change(state, actor.ID, "gold", bg1, actor.Gold, "pay_gold"),
			change(state, target.ID, "food", bf2, target.Food, "sell_food"),
			change(state, target.ID, "gold", bg2, target.Gold, "receive_gold"),
		)
		out.Events = append(out.Events, world.WorldEvent{DayIndex: state.DayIndex, Kind: "trade", Summary: fmt.Sprintf("%s 向 %s 购买食物 %d", actor.Name, target.Name, payload.Food)})
		res = protocol.ResultPayload{Accepted: true, Reason: "trade_done"}

	case protocol.IntentStealFood:
		target, ok := state.Residents[payload.TargetID]
		if !ok || !target.Alive {
			res.Reason = "target_unavailable"
			break
		}
		if payload.Food <= 0 || target.Food < payload.Food {
			res.Reason = "target_no_food"
			break
		}
		roll := deterministicRoll(msg.ID, state.DayIndex)
		threshold := max(5, payload.Confidence-state.SecurityPressure/2)
		if roll < threshold {
			bf1, bf2 := actor.Food, target.Food
			actor.Food += payload.Food
			target.Food -= payload.Food
			state.SocialPressure += 8
			state.SecurityPressure += 6
			out.Changes = append(out.Changes,
				change(state, actor.ID, "food", bf1, actor.Food, "steal_success"),
				change(state, target.ID, "food", bf2, target.Food, "stolen"),
			)
			out.Events = append(out.Events, world.WorldEvent{DayIndex: state.DayIndex, Kind: "crime", Summary: fmt.Sprintf("%s 成功偷窃 %s 的食物", actor.Name, target.Name)})
			res = protocol.ResultPayload{Accepted: true, Reason: "steal_success"}
		} else {
			state.SecurityPressure += 10
			state.TrustIndex = maxFloat(0, state.TrustIndex-0.03)
			out.Events = append(out.Events, world.WorldEvent{DayIndex: state.DayIndex, Kind: "crime", Summary: fmt.Sprintf("%s 盗窃失败并引发警觉", actor.Name)})
			res = protocol.ResultPayload{Accepted: false, Reason: "steal_failed"}
		}

	case protocol.IntentHeal:
		if payload.TargetID == "" {
			before := actor.Stats.Energy
			actor.Stats.Energy = max(0, actor.Stats.Energy-15)
			state.TrustIndex = minFloat(1, state.TrustIndex+0.02)
			out.Changes = append(out.Changes, change(state, actor.ID, "energy", before, actor.Stats.Energy, "community_heal_shift"))
			out.Events = append(out.Events, world.WorldEvent{DayIndex: state.DayIndex, Kind: "service", Summary: fmt.Sprintf("%s 进行社区义诊", actor.Name)})
			res = protocol.ResultPayload{Accepted: true, Reason: "heal_shift_done"}
			break
		}
		doc, ok := state.Residents[payload.TargetID]
		if !ok || !doc.Alive {
			res.Reason = "doctor_unavailable"
			break
		}
		if actor.Gold < payload.Gold {
			res.Reason = "insufficient_gold"
			break
		}
		beforeHealth := actor.Stats.Health
		beforeGoldActor := actor.Gold
		beforeGoldDoc := doc.Gold
		beforeEnergyDoc := doc.Stats.Energy
		actor.Stats.Health = min(100, actor.Stats.Health+25)
		actor.Gold -= payload.Gold
		doc.Gold += payload.Gold
		doc.Stats.Energy = max(0, doc.Stats.Energy-12)
		out.Changes = append(out.Changes,
			change(state, actor.ID, "health", beforeHealth, actor.Stats.Health, "healed"),
			change(state, actor.ID, "gold", beforeGoldActor, actor.Gold, "pay_heal_fee"),
			change(state, doc.ID, "gold", beforeGoldDoc, doc.Gold, "heal_income"),
			change(state, doc.ID, "energy", beforeEnergyDoc, doc.Stats.Energy, "heal_fatigue"),
		)
		out.Events = append(out.Events, world.WorldEvent{DayIndex: state.DayIndex, Kind: "heal", Summary: fmt.Sprintf("%s 接受 %s 的治疗", actor.Name, doc.Name)})
		res = protocol.ResultPayload{Accepted: true, Reason: "heal_done"}

	case protocol.IntentTellStory:
		beforeGold := actor.Gold
		actor.Gold += 1
		state.TrustIndex = minFloat(1, state.TrustIndex+0.01)
		out.Changes = append(out.Changes, change(state, actor.ID, "gold", beforeGold, actor.Gold, "story_tip"))
		out.Events = append(out.Events, world.WorldEvent{DayIndex: state.DayIndex, Kind: "public_opinion", Summary: fmt.Sprintf("%s 传播故事影响舆论", actor.Name)})
		res = protocol.ResultPayload{Accepted: true, Reason: "story_done"}

	case protocol.IntentRest:
		before := actor.Stats.Energy
		actor.Stats.Energy = min(100, actor.Stats.Energy+35)
		out.Changes = append(out.Changes, change(state, actor.ID, "energy", before, actor.Stats.Energy, "rest_recover"))
		res = protocol.ResultPayload{Accepted: true, Reason: "rest_done"}

	case protocol.IntentNoop:
		res = protocol.ResultPayload{Accepted: true, Reason: "noop"}
	default:
		res.Reason = "unknown_intent"
	}

	out.Result.Payload = protocol.EncodePayload(res)
	return out
}

func deterministicRoll(seed string, day int) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(fmt.Sprintf("%s-%d", seed, day)))
	return int(h.Sum32() % 100)
}

func change(state *world.WorldState, actorID, field string, before, after any, reason string) world.WorldChange {
	return world.WorldChange{DayIndex: state.DayIndex, ActorID: actorID, Field: field, Before: before, After: after, Reason: reason}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

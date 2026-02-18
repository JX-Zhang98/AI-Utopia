package engine

import (
	"fmt"
	"sort"

	"ai-utopia/internal/agent"
	"ai-utopia/internal/arbiter"
	"ai-utopia/internal/metrics"
	"ai-utopia/internal/protocol"
	"ai-utopia/internal/world"
)

type WorldManager struct {
	State          *world.WorldState
	Scheduler      *world.Scheduler
	Arbiter        *arbiter.Arbiter
	Agents         map[string]agent.Agent
	History        []world.WorldEvent
	Changes        []world.WorldChange
	MessageArchive []protocol.Message
}

func NewWorldManager(state *world.WorldState, agents map[string]agent.Agent) *WorldManager {
	wm := &WorldManager{
		State:     state,
		Scheduler: world.NewScheduler(),
		Arbiter:   arbiter.New(),
		Agents:    agents,
	}
	wm.bootstrapScheduledEvents()
	return wm
}

func (wm *WorldManager) RunDays(days int) {
	for i := 0; i < days; i++ {
		wm.Step()
	}
}

func (wm *WorldManager) Step() {
	wm.State.DayIndex++

	for _, task := range wm.Scheduler.PopDue(wm.State.DayIndex) {
		events := task.Run(wm.State)
		wm.History = append(wm.History, events...)
	}

	ids := make([]string, 0, len(wm.Agents))
	for id := range wm.Agents {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	for _, id := range ids {
		r := wm.State.Residents[id]
		if r == nil || !r.Alive {
			continue
		}
		ctx := wm.buildContext(id)
		proposals := wm.Agents[id].Decide(ctx)
		for _, proposal := range proposals {
			wm.MessageArchive = append(wm.MessageArchive, proposal)
			out := wm.Arbiter.Evaluate(wm.State, proposal)
			wm.MessageArchive = append(wm.MessageArchive, out.Result)
			wm.History = append(wm.History, out.Events...)
			wm.Changes = append(wm.Changes, out.Changes...)
			wm.Agents[id].ApplyMemory(fmt.Sprintf("day=%d intent=%s", wm.State.DayIndex, proposal.Intent))
		}
	}

	wm.applyEndOfDay()
	wm.recomputeIndices()
	wm.State.Date.AdvanceOneDay()
}

func (wm *WorldManager) buildContext(selfID string) agent.DecisionContext {
	residents := make([]world.Resident, 0, len(wm.State.Residents))
	for _, r := range wm.State.Residents {
		residents = append(residents, cloneResident(r))
	}
	return agent.DecisionContext{
		DayIndex:   wm.State.DayIndex,
		Date:       wm.State.Date,
		Self:       cloneResident(wm.State.Residents[selfID]),
		Residents:  residents,
		WorldState: cloneState(wm.State),
	}
}

func (wm *WorldManager) applyEndOfDay() {
	for _, r := range wm.State.Residents {
		if !r.Alive {
			continue
		}
		beforeFood := r.Food
		beforeHealth := r.Stats.Health
		beforeEnergy := r.Stats.Energy

		r.Food = max(0, r.Food-1)
		if r.Food == 0 {
			r.Stats.Health = max(0, r.Stats.Health-12)
		} else {
			r.Stats.Health = min(100, r.Stats.Health+2)
		}
		r.Stats.Energy = min(100, r.Stats.Energy+8)

		if beforeFood != r.Food {
			wm.Changes = append(wm.Changes, world.WorldChange{DayIndex: wm.State.DayIndex, ActorID: r.ID, Field: "food", Before: beforeFood, After: r.Food, Reason: "daily_consumption"})
		}
		if beforeHealth != r.Stats.Health {
			wm.Changes = append(wm.Changes, world.WorldChange{DayIndex: wm.State.DayIndex, ActorID: r.ID, Field: "health", Before: beforeHealth, After: r.Stats.Health, Reason: "daily_health_update"})
		}
		if beforeEnergy != r.Stats.Energy {
			wm.Changes = append(wm.Changes, world.WorldChange{DayIndex: wm.State.DayIndex, ActorID: r.ID, Field: "energy", Before: beforeEnergy, After: r.Stats.Energy, Reason: "daily_recovery"})
		}

		if r.Stats.Health <= 0 {
			beforeAlive := r.Alive
			r.Alive = false
			wm.Changes = append(wm.Changes, world.WorldChange{
				DayIndex: wm.State.DayIndex,
				ActorID:  r.ID,
				Field:    "alive",
				Before:   beforeAlive,
				After:    r.Alive,
				Reason:   "health_zero_death",
			})
			wm.History = append(wm.History, world.WorldEvent{DayIndex: wm.State.DayIndex, Kind: "death", Summary: fmt.Sprintf("%s 因健康归零死亡", r.Name)})
		}
	}
}

func (wm *WorldManager) recomputeIndices() {
	wealth := make([]float64, 0, len(wm.State.Residents))
	alive := 0
	for _, r := range wm.State.Residents {
		if !r.Alive {
			continue
		}
		alive++
		wealth = append(wealth, float64(r.Gold+r.Food))
	}
	wm.State.TrustIndex = clamp(wm.State.TrustIndex, 0, 1)
	wm.State.OrderIndex = clamp(1.0-float64(wm.State.SecurityPressure)/100.0, -1, 1)
	wm.State.FreedomIndex = clamp(1.0-float64(wm.State.SocialPressure)/120.0, 0, 1)
	_ = alive
	_ = metrics.Gini(wealth)
}

func (wm *WorldManager) Gini() float64 {
	wealth := make([]float64, 0, len(wm.State.Residents))
	for _, r := range wm.State.Residents {
		if r.Alive {
			wealth = append(wealth, float64(r.Gold+r.Food))
		}
	}
	return metrics.Gini(wealth)
}

func (wm *WorldManager) bootstrapScheduledEvents() {
	wm.Scheduler.Add(world.ScheduledTask{
		DayIndex: 5,
		Name:     "rumor_wave",
		Run: func(state *world.WorldState) []world.WorldEvent {
			state.SocialPressure += 5
			state.TrustIndex = clamp(state.TrustIndex-0.02, 0, 1)
			return []world.WorldEvent{{DayIndex: state.DayIndex, Kind: "info", Summary: "谣言扩散，社区信任下降"}}
		},
	})
	wm.Scheduler.Add(world.ScheduledTask{
		DayIndex: 8,
		Name:     "market_day",
		Run: func(state *world.WorldState) []world.WorldEvent {
			for _, r := range state.Residents {
				if r.Alive && r.Role == "富商" {
					r.Gold += 3
				}
			}
			return []world.WorldEvent{{DayIndex: state.DayIndex, Kind: "external", Summary: "外来商队到访，市场活跃"}}
		},
	})
}

func cloneResident(r *world.Resident) world.Resident {
	if r == nil {
		return world.Resident{}
	}
	skills := make(map[string]int, len(r.Skills))
	for k, v := range r.Skills {
		skills[k] = v
	}
	memory := append([]string(nil), r.Memory...)
	return world.Resident{
		ID:           r.ID,
		Name:         r.Name,
		Age:          r.Age,
		Role:         r.Role,
		SystemPrompt: r.SystemPrompt,
		Memory:       memory,
		Food:         r.Food,
		Gold:         r.Gold,
		Stats:        r.Stats,
		Skills:       skills,
		Alive:        r.Alive,
	}
}

func cloneState(s *world.WorldState) world.WorldState {
	copyS := *s
	copyS.Residents = make(map[string]*world.Resident, len(s.Residents))
	for id, r := range s.Residents {
		cloned := cloneResident(r)
		copyS.Residents[id] = &cloned
	}
	return copyS
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

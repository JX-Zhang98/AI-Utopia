package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"ai-utopia/internal/engine"
	"ai-utopia/internal/protocol"
	"ai-utopia/internal/world"
)

func main() {
	state, agents := engine.NewDefaultWorld()
	initial := captureInitialState(state)
	wm := engine.NewWorldManager(state, agents)

	wm.RunDays(12)

	fmt.Printf("== Dawn Hollow Simulation ==\n")
	fmt.Printf("Date: %s (Day %d)\n", wm.State.Date.String(), wm.State.DayIndex)
	fmt.Printf("Alive: %d/%d\n", aliveCount(wm), len(wm.State.Residents))
	fmt.Printf("Trust: %.2f | Order: %.2f | Freedom: %.2f | Gini: %.3f\n", wm.State.TrustIndex, wm.State.OrderIndex, wm.State.FreedomIndex, wm.Gini())
	fmt.Printf("Events: %d | Changes: %d | Messages: %d\n\n", len(wm.History), len(wm.Changes), len(wm.MessageArchive))

	fmt.Println("\n== Daily CLI View ==")
	renderDailyTwoColumns(wm, initial)
}

func aliveCount(wm *engine.WorldManager) int {
	count := 0
	for _, r := range wm.State.Residents {
		if r.Alive {
			count++
		}
	}
	return count
}

func tailEvents(wm *engine.WorldManager, n int) []struct {
	DayIndex int
	Kind     string
	Summary  string
} {
	if n >= len(wm.History) {
		res := make([]struct {
			DayIndex int
			Kind     string
			Summary  string
		}, 0, len(wm.History))
		for _, e := range wm.History {
			res = append(res, struct {
				DayIndex int
				Kind     string
				Summary  string
			}{DayIndex: e.DayIndex, Kind: e.Kind, Summary: e.Summary})
		}
		return res
	}
	start := len(wm.History) - n
	res := make([]struct {
		DayIndex int
		Kind     string
		Summary  string
	}, 0, n)
	for _, e := range wm.History[start:] {
		res = append(res, struct {
			DayIndex int
			Kind     string
			Summary  string
		}{DayIndex: e.DayIndex, Kind: e.Kind, Summary: e.Summary})
	}
	return res
}

type residentStatus struct {
	Food   int
	Gold   int
	Health int
	Energy int
	Alive  bool
}

func captureInitialState(state *world.WorldState) map[string]residentStatus {
	out := make(map[string]residentStatus, len(state.Residents))
	for id, r := range state.Residents {
		out[id] = residentStatus{
			Food:   r.Food,
			Gold:   r.Gold,
			Health: r.Stats.Health,
			Energy: r.Stats.Energy,
			Alive:  r.Alive,
		}
	}
	return out
}

func renderDailyTwoColumns(wm *engine.WorldManager, initial map[string]residentStatus) {
	ids := residentIDs(wm)
	names := residentNames(wm)
	actions := buildDailyActionLines(wm, names, ids)
	status := buildDailyStatusLines(wm, initial, names, ids)

	const leftWidth = 58
	for day := 1; day <= wm.State.DayIndex; day++ {
		fmt.Printf("\nDay %02d\n", day)
		fmt.Printf("%-*s | %s\n", leftWidth, "左栏: 每人动作", "右栏: 财富/健康等变化")
		fmt.Printf("%s-+-%s\n", strings.Repeat("-", leftWidth), strings.Repeat("-", leftWidth))
		printTwoColumns(actions[day], status[day], leftWidth)
	}
}

func buildDailyActionLines(wm *engine.WorldManager, names map[string]string, ids []string) map[int][]string {
	out := make(map[int][]string)
	byDayActor := make(map[int]map[string][]string)
	for _, msg := range wm.MessageArchive {
		if msg.Type != protocol.MessageTypeActionProposal {
			continue
		}
		if _, ok := byDayActor[msg.Day]; !ok {
			byDayActor[msg.Day] = make(map[string][]string)
		}
		label := string(msg.Intent)
		var payload protocol.ActionPayload
		if len(msg.Payload) > 0 && json.Unmarshal(msg.Payload, &payload) == nil && payload.Reason != "" {
			label += "(" + payload.Reason + ")"
		}
		byDayActor[msg.Day][msg.From] = append(byDayActor[msg.Day][msg.From], label)
	}
	for day := 1; day <= wm.State.DayIndex; day++ {
		lines := make([]string, 0, len(ids))
		for _, id := range ids {
			acts := byDayActor[day][id]
			if len(acts) == 0 {
				lines = append(lines, fmt.Sprintf("%s: -", names[id]))
				continue
			}
			lines = append(lines, fmt.Sprintf("%s: %s", names[id], strings.Join(acts, ", ")))
		}
		out[day] = lines
	}
	return out
}

func buildDailyStatusLines(wm *engine.WorldManager, initial map[string]residentStatus, names map[string]string, ids []string) map[int][]string {
	out := make(map[int][]string)
	current := copyStatusMap(initial)
	idx := 0
	for day := 1; day <= wm.State.DayIndex; day++ {
		dayStart := copyStatusMap(current)
		for idx < len(wm.Changes) && wm.Changes[idx].DayIndex == day {
			applyChange(current, wm.Changes[idx])
			idx++
		}
		dayEnd := copyStatusMap(current)

		lines := make([]string, 0, len(ids))
		for _, id := range ids {
			s := dayStart[id]
			e := dayEnd[id]
			lines = append(lines, fmt.Sprintf(
				"%s: W%d->%d H%d->%d E%d->%d F%d->%d G%d->%d %s->%s",
				names[id],
				s.Food+s.Gold, e.Food+e.Gold,
				s.Health, e.Health,
				s.Energy, e.Energy,
				s.Food, e.Food,
				s.Gold, e.Gold,
				boolToCN(s.Alive), boolToCN(e.Alive),
			))
		}
		out[day] = lines
	}
	return out
}

func printTwoColumns(left, right []string, width int) {
	n := len(left)
	if len(right) > n {
		n = len(right)
	}
	for i := 0; i < n; i++ {
		lv := ""
		rv := ""
		if i < len(left) {
			lv = left[i]
		}
		if i < len(right) {
			rv = right[i]
		}
		fmt.Printf("%-*s | %s\n", width, trimToRunes(lv, width), trimToRunes(rv, width))
	}
}

func trimToRunes(s string, width int) string {
	r := []rune(s)
	if len(r) <= width {
		return s
	}
	if width <= 3 {
		return string(r[:width])
	}
	return string(r[:width-3]) + "..."
}

func residentIDs(wm *engine.WorldManager) []string {
	ids := make([]string, 0, len(wm.State.Residents))
	for id := range wm.State.Residents {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func residentNames(wm *engine.WorldManager) map[string]string {
	names := make(map[string]string, len(wm.State.Residents))
	for id, r := range wm.State.Residents {
		names[id] = r.Name + "(" + id + ")"
	}
	return names
}

func copyStatusMap(in map[string]residentStatus) map[string]residentStatus {
	out := make(map[string]residentStatus, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func applyChange(current map[string]residentStatus, c world.WorldChange) {
	s := current[c.ActorID]
	switch c.Field {
	case "food":
		if v, ok := toInt(c.After); ok {
			s.Food = v
		}
	case "gold":
		if v, ok := toInt(c.After); ok {
			s.Gold = v
		}
	case "health":
		if v, ok := toInt(c.After); ok {
			s.Health = v
		}
	case "energy":
		if v, ok := toInt(c.After); ok {
			s.Energy = v
		}
	case "alive":
		if v, ok := c.After.(bool); ok {
			s.Alive = v
		}
	}
	current[c.ActorID] = s
}

func toInt(v any) (int, bool) {
	switch x := v.(type) {
	case int:
		return x, true
	case int32:
		return int(x), true
	case int64:
		return int(x), true
	case float64:
		return int(x), true
	case string:
		n, err := strconv.Atoi(x)
		return n, err == nil
	default:
		return 0, false
	}
}

func boolToCN(v bool) string {
	if v {
		return "生"
	}
	return "亡"
}

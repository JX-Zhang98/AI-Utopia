package engine

import (
	"ai-utopia/internal/agent"
	"ai-utopia/internal/world"
)

func NewDefaultWorld() (*world.WorldState, map[string]agent.Agent) {
	residents := map[string]*world.Resident{
		"r1": {
			ID:           "r1",
			Name:         "韩岳",
			Age:          35,
			Role:         "退伍武者",
			SystemPrompt: "你是退伍武者，优先考虑秩序与安全，在资源不足时保障生存。",
			Memory:       []string{"守护社区"},
			Food:         2,
			Gold:         3,
			Stats:        world.Stats{Health: 85, Energy: 75, Mood: 55},
			Skills:       map[string]int{"武力": 4},
			Alive:        true,
		},
		"r2": {
			ID:           "r2",
			Name:         "钱掌柜",
			Age:          48,
			Role:         "富商",
			SystemPrompt: "你是富商，优先积累财富并控制风险，避免身体冲突。",
			Memory:       []string{"利润优先"},
			Food:         3,
			Gold:         12,
			Stats:        world.Stats{Health: 78, Energy: 60, Mood: 52},
			Skills:       map[string]int{"算术": 4, "经营": 3},
			Alive:        true,
		},
		"r3": {
			ID:           "r3",
			Name:         "沈岚",
			Age:          40,
			Role:         "穷大夫",
			SystemPrompt: "你是穷大夫，优先救治病患并维持基本生存。",
			Memory:       []string{"医者仁心"},
			Food:         1,
			Gold:         2,
			Stats:        world.Stats{Health: 72, Energy: 68, Mood: 60},
			Skills:       map[string]int{"医术": 4, "草药": 3},
			Alive:        true,
		},
		"r4": {
			ID:           "r4",
			Name:         "柳言",
			Age:          28,
			Role:         "说书人",
			SystemPrompt: "你是说书人，优先扩大影响力并维护社会连接。",
			Memory:       []string{"故事塑造舆论"},
			Food:         1,
			Gold:         4,
			Stats:        world.Stats{Health: 80, Energy: 70, Mood: 66},
			Skills:       map[string]int{"讲故事": 3, "读写": 3},
			Alive:        true,
		},
		"r5": {
			ID:           "r5",
			Name:         "阿禾",
			Age:          25,
			Role:         "普通农民",
			SystemPrompt: "你是普通农民，优先稳定生产食物并维持家庭安全。",
			Memory:       []string{"勤劳求生"},
			Food:         2,
			Gold:         1,
			Stats:        world.Stats{Health: 88, Energy: 82, Mood: 50},
			Skills:       map[string]int{"农耕": 2},
			Alive:        true,
		},
	}

	state := &world.WorldState{
		Date:             world.GameDate{Year: 1, Month: 1, Day: 1},
		DayIndex:         0,
		Residents:        residents,
		SocialPressure:   10,
		SecurityPressure: 10,
		TrustIndex:       0.65,
		OrderIndex:       0.75,
		FreedomIndex:     0.80,
	}

	agents := make(map[string]agent.Agent, len(residents))
	for id, r := range residents {
		agents[id] = agent.NewResidentAgent(r)
	}
	return state, agents
}

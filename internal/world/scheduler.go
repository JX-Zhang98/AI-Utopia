package world

import "sort"

type ScheduledTask struct {
	DayIndex int
	Name     string
	Run      func(*WorldState) []WorldEvent
}

type Scheduler struct {
	tasks []ScheduledTask
}

func NewScheduler() *Scheduler {
	return &Scheduler{}
}

func (s *Scheduler) Add(task ScheduledTask) {
	s.tasks = append(s.tasks, task)
	sort.Slice(s.tasks, func(i, j int) bool {
		if s.tasks[i].DayIndex == s.tasks[j].DayIndex {
			return s.tasks[i].Name < s.tasks[j].Name
		}
		return s.tasks[i].DayIndex < s.tasks[j].DayIndex
	})
}

func (s *Scheduler) PopDue(day int) []ScheduledTask {
	if len(s.tasks) == 0 {
		return nil
	}
	split := 0
	for split < len(s.tasks) && s.tasks[split].DayIndex <= day {
		split++
	}
	if split == 0 {
		return nil
	}
	due := append([]ScheduledTask(nil), s.tasks[:split]...)
	s.tasks = append([]ScheduledTask(nil), s.tasks[split:]...)
	return due
}

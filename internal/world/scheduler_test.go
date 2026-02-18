package world

import "testing"

func TestSchedulerPopDue(t *testing.T) {
	s := NewScheduler()
	s.Add(ScheduledTask{DayIndex: 3, Name: "c"})
	s.Add(ScheduledTask{DayIndex: 1, Name: "a"})
	s.Add(ScheduledTask{DayIndex: 2, Name: "b"})

	due := s.PopDue(2)
	if len(due) != 2 {
		t.Fatalf("expected 2 due tasks, got %d", len(due))
	}
	if due[0].Name != "a" || due[1].Name != "b" {
		t.Fatalf("unexpected due order: %+v", due)
	}

	remaining := s.PopDue(10)
	if len(remaining) != 1 || remaining[0].Name != "c" {
		t.Fatalf("unexpected remaining tasks: %+v", remaining)
	}
}

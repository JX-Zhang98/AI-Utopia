package world

import (
	"fmt"
	"sort"
)

type Season string

const (
	Spring Season = "Spring"
	Summer Season = "Summer"
	Autumn Season = "Autumn"
	Winter Season = "Winter"
)

type GameDate struct {
	Year  int
	Month int
	Day   int
}

func (d GameDate) String() string {
	return fmt.Sprintf("Y%d-M%02d-D%02d", d.Year, d.Month, d.Day)
}

func (d GameDate) Season() Season {
	switch {
	case d.Month >= 1 && d.Month <= 3:
		return Spring
	case d.Month >= 4 && d.Month <= 6:
		return Summer
	case d.Month >= 7 && d.Month <= 9:
		return Autumn
	default:
		return Winter
	}
}

func (d *GameDate) AdvanceOneDay() {
	d.Day++
	if d.Day > 30 {
		d.Day = 1
		d.Month++
	}
	if d.Month > 12 {
		d.Month = 1
		d.Year++
	}
}

type Stats struct {
	Health int
	Energy int
	Mood   int
}

type Resident struct {
	ID           string
	Name         string
	Age          int
	Role         string
	SystemPrompt string
	Memory       []string
	Food         int
	Gold         int
	Stats        Stats
	Skills       map[string]int
	Alive        bool
}

type WorldState struct {
	Date             GameDate
	DayIndex         int
	Residents        map[string]*Resident
	SocialPressure   int
	SecurityPressure int
	TrustIndex       float64
	OrderIndex       float64
	FreedomIndex     float64
}

type WorldEvent struct {
	DayIndex int
	Kind     string
	Summary  string
	Meta     map[string]any
}

type WorldChange struct {
	DayIndex int
	ActorID  string
	Field    string
	Before   any
	After    any
	Reason   string
}

type SnapshotResident struct {
	ID    string `json:"id"`
	Food  int    `json:"food"`
	Gold  int    `json:"gold"`
	Alive bool   `json:"alive"`
}

type Snapshot struct {
	DayIndex  int                `json:"day_index"`
	Date      string             `json:"date"`
	Residents []SnapshotResident `json:"residents"`
}

func (w *WorldState) ToSnapshot() Snapshot {
	ids := make([]string, 0, len(w.Residents))
	for id := range w.Residents {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	rows := make([]SnapshotResident, 0, len(ids))
	for _, id := range ids {
		r := w.Residents[id]
		rows = append(rows, SnapshotResident{ID: r.ID, Food: r.Food, Gold: r.Gold, Alive: r.Alive})
	}
	return Snapshot{DayIndex: w.DayIndex, Date: w.Date.String(), Residents: rows}
}

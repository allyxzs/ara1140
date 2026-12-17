package main

import (
	"fmt"
	"math"
	"sort"
)

// Entry is one user-reported sound exposure / routine activity.
// EstimatedDb is a value informed by the user: this program does not
// measure sound and cannot know the real level at the ear.
type Entry struct {
	Date        string  `json:"date"`
	Activity    string  `json:"activity"`
	Minutes     float64 `json:"minutes"`
	EstimatedDb float64 `json:"estimatedDb"`
}

// HearingAidCare is a daily care checklist (hearing aids, protection, rest).
type HearingAidCare struct {
	Cleaned        bool `json:"cleaned"`
	BatteryChecked bool `json:"batteryChecked"`
	ProtectionUsed bool `json:"protectionUsed"`
	QuietBreaks    bool `json:"quietBreaks"`
	DryStorage     bool `json:"dryStorage"`
}

type EntryReport struct {
	Date           string  `json:"date"`
	Activity       string  `json:"activity"`
	Minutes        float64 `json:"minutes"`
	EstimatedDb    float64 `json:"estimatedDb"`
	AllowedMinutes float64 `json:"allowedMinutes"`
	DosePct        float64 `json:"dosePct"`
	SharePct       float64 `json:"sharePct"`
}

type DayReport struct {
	Date    string  `json:"date"`
	DosePct float64 `json:"dosePct"`
	Status  string  `json:"status"` // low|moderate|high|very_high
}

type ChecklistReport struct {
	Done    int      `json:"done"`
	Total   int      `json:"total"`
	Pct     float64  `json:"pct"`
	Missing []string `json:"missing"`
}

type Summary struct {
	Agent           string          `json:"agent"`
	Date            string          `json:"date"`
	Count           int             `json:"count"`
	Days            int             `json:"days"`
	TotalDosePct    float64         `json:"totalDosePct"`
	AvgDailyDosePct float64         `json:"avgDailyDosePct"`
	MaxDailyDosePct float64         `json:"maxDailyDosePct"`
	MaxDay          string          `json:"maxDay"`
	Status          string          `json:"status"`
	TopActivity     string          `json:"topActivity"`
	Daily           []DayReport     `json:"daily"`
	Entries         []EntryReport   `json:"entries"`
	Checklist       ChecklistReport `json:"checklist"`
	Alerts          []string        `json:"alerts"`
	UrgentWarnings  []string        `json:"urgentWarnings"`
	EstimateNote    string          `json:"estimateNote"`
}

// AllowedMinutes applies the 85 dB / 8 h criterion with a 3 dB exchange
// rate (NIOSH-style): allowed = 480 / 2^((dB-85)/3) minutes.
func AllowedMinutes(db float64) float64 {
	return 480 / math.Pow(2, (db-85)/3)
}

// DosePct is the estimated share of one full daily dose, in percent.
// 85 dB for 480 min = 100%; 88 dB for 240 min = 100%.
func DosePct(minutes, db float64) float64 {
	return minutes / AllowedMinutes(db) * 100
}

func DoseStatus(pct float64) string {
	switch {
	case pct >= 200:
		return "very_high"
	case pct >= 100:
		return "high"
	case pct >= 50:
		return "moderate"
	default:
		return "low"
	}
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func checklistReport(c HearingAidCare) ChecklistReport {
	items := []struct {
		key  string
		done bool
	}{
		{"cleaned", c.Cleaned},
		{"batteryChecked", c.BatteryChecked},
		{"protectionUsed", c.ProtectionUsed},
		{"quietBreaks", c.QuietBreaks},
		{"dryStorage", c.DryStorage},
	}
	rep := ChecklistReport{Total: len(items), Missing: []string{}}
	for _, it := range items {
		if it.done {
			rep.Done++
		} else {
			rep.Missing = append(rep.Missing, it.key)
		}
	}
	rep.Pct = round2(float64(rep.Done) / float64(rep.Total) * 100)
	return rep
}

func Analyze(entries []Entry, care HearingAidCare) (Summary, error) {
	if len(entries) == 0 {
		return Summary{}, fmt.Errorf("no entries")
	}
	s := Summary{
		Agent: "ara1140", Date: "2026-12-17", Count: len(entries),
		Alerts:         []string{},
		UrgentWarnings: []string{"sudden_hearing_loss", "sudden_one_sided_tinnitus", "severe_dizziness"},
		EstimateNote:   "Estimated dose from user-reported levels; not a sound measurement.",
	}
	byDay := map[string]float64{}
	loud := false
	for _, e := range entries {
		if e.Date == "" || e.Activity == "" {
			return Summary{}, fmt.Errorf("entry without date or activity")
		}
		if e.Minutes <= 0 || e.Minutes > 1440 {
			return Summary{}, fmt.Errorf("minutes out of range in %s", e.Activity)
		}
		if e.EstimatedDb < 30 || e.EstimatedDb > 140 {
			return Summary{}, fmt.Errorf("estimatedDb out of range (30-140) in %s", e.Activity)
		}
		dose := DosePct(e.Minutes, e.EstimatedDb)
		byDay[e.Date] += dose
		s.TotalDosePct += dose
		if e.EstimatedDb >= 85 {
			loud = true
		}
		s.Entries = append(s.Entries, EntryReport{
			Date: e.Date, Activity: e.Activity, Minutes: e.Minutes,
			EstimatedDb: e.EstimatedDb, AllowedMinutes: round2(AllowedMinutes(e.EstimatedDb)),
			DosePct: round2(dose),
		})
	}
	for i := range s.Entries {
		if s.TotalDosePct > 0 {
			s.Entries[i].SharePct = round2(s.Entries[i].DosePct / s.TotalDosePct * 100)
		}
	}
	sort.SliceStable(s.Entries, func(i, j int) bool { return s.Entries[i].DosePct > s.Entries[j].DosePct })
	s.TopActivity = s.Entries[0].Activity

	dates := make([]string, 0, len(byDay))
	for d := range byDay {
		dates = append(dates, d)
	}
	sort.Strings(dates)
	s.Days = len(dates)
	for _, d := range dates {
		pct := byDay[d]
		s.Daily = append(s.Daily, DayReport{Date: d, DosePct: round2(pct), Status: DoseStatus(pct)})
		if pct > s.MaxDailyDosePct {
			s.MaxDailyDosePct = pct
			s.MaxDay = d
		}
	}
	s.AvgDailyDosePct = round2(s.TotalDosePct / float64(s.Days))
	s.MaxDailyDosePct = round2(s.MaxDailyDosePct)
	s.TotalDosePct = round2(s.TotalDosePct)
	s.Status = DoseStatus(s.MaxDailyDosePct)
	s.Checklist = checklistReport(care)

	if s.MaxDailyDosePct >= 200 {
		s.Alerts = append(s.Alerts, "dose_over_200")
	} else if s.MaxDailyDosePct >= 100 {
		s.Alerts = append(s.Alerts, "dose_over_100")
	}
	for _, e := range entries {
		if e.EstimatedDb >= 100 {
			s.Alerts = append(s.Alerts, "very_loud_entry")
			break
		}
	}
	if loud && !care.ProtectionUsed {
		s.Alerts = append(s.Alerts, "protection_missing")
	}
	if s.MaxDailyDosePct >= 50 && !care.QuietBreaks {
		s.Alerts = append(s.Alerts, "quiet_breaks_missing")
	}
	if s.Checklist.Done < s.Checklist.Total {
		s.Alerts = append(s.Alerts, "care_incomplete")
	}
	return s, nil
}

func DemoData() ([]Entry, HearingAidCare) {
	entries := []Entry{
		{Date: "2026-12-14", Activity: "Gym class", Minutes: 60, EstimatedDb: 86},
		{Date: "2026-12-15", Activity: "Office", Minutes: 420, EstimatedDb: 68},
		{Date: "2026-12-15", Activity: "Headphones", Minutes: 90, EstimatedDb: 82},
		{Date: "2026-12-16", Activity: "Workshop", Minutes: 180, EstimatedDb: 88},
		{Date: "2026-12-16", Activity: "Traffic commute", Minutes: 60, EstimatedDb: 78},
		{Date: "2026-12-17", Activity: "Live music rehearsal", Minutes: 120, EstimatedDb: 94},
		{Date: "2026-12-17", Activity: "Quiet reading", Minutes: 60, EstimatedDb: 45},
	}
	care := HearingAidCare{Cleaned: true, BatteryChecked: true, ProtectionUsed: false, QuietBreaks: true, DryStorage: true}
	return entries, care
}

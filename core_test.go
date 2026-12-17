package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestDoseFormula(t *testing.T) {
	if math.Abs(DosePct(480, 85)-100) > 0.001 {
		t.Errorf("85dB/480min = %v, want 100", DosePct(480, 85))
	}
	if math.Abs(DosePct(240, 88)-100) > 0.001 {
		t.Errorf("88dB/240min = %v, want 100", DosePct(240, 88))
	}
	if math.Abs(DosePct(60, 94)-100) > 0.001 {
		t.Errorf("94dB/60min = %v, want 100", DosePct(60, 94))
	}
	if math.Abs(AllowedMinutes(82)-960) > 0.001 {
		t.Errorf("allowed 82dB = %v, want 960", AllowedMinutes(82))
	}
}

func TestDoseStatus(t *testing.T) {
	cases := map[float64]string{10: "low", 50: "moderate", 100: "high", 250: "very_high"}
	for v, want := range cases {
		if DoseStatus(v) != want {
			t.Errorf("%v: %s != %s", v, DoseStatus(v), want)
		}
	}
}

func TestAnalyzeDemo(t *testing.T) {
	entries, care := DemoData()
	s, err := Analyze(entries, care)
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 7 || s.Days != 4 || s.TopActivity != "Live music rehearsal" {
		t.Fatalf("%+v", s)
	}
	if s.MaxDay != "2026-12-17" || s.MaxDailyDosePct < 199 || s.MaxDailyDosePct > 201 {
		t.Fatalf("max day %+v", s)
	}
	if s.Checklist.Done != 4 || len(s.Checklist.Missing) != 1 || s.Checklist.Missing[0] != "protectionUsed" {
		t.Fatalf("checklist %+v", s.Checklist)
	}
	found := false
	for _, a := range s.Alerts {
		if a == "dose_over_200" || a == "protection_missing" {
			found = true
		}
	}
	if !found || len(s.UrgentWarnings) != 3 {
		t.Fatalf("alerts %v urgent %v", s.Alerts, s.UrgentWarnings)
	}
	// entries sorted by dose desc, shares sum ~100
	var share float64
	for _, e := range s.Entries {
		share += e.SharePct
	}
	if share < 99 || share > 101 {
		t.Errorf("shares sum %v", share)
	}
}

func TestAnalyzeErrors(t *testing.T) {
	if _, err := Analyze(nil, HearingAidCare{}); err == nil {
		t.Fatal("empty should fail")
	}
	if _, err := Analyze([]Entry{{Date: "2026-12-17", Activity: "x", Minutes: 0, EstimatedDb: 80}}, HearingAidCare{}); err == nil {
		t.Fatal("zero minutes should fail")
	}
	if _, err := Analyze([]Entry{{Date: "2026-12-17", Activity: "x", Minutes: 10, EstimatedDb: 200}}, HearingAidCare{}); err == nil {
		t.Fatal("db out of range should fail")
	}
}

func TestChartDeterministic(t *testing.T) {
	entries, care := DemoData()
	s, _ := Analyze(entries, care)
	a, b := ChartSVG(s), ChartSVG(s)
	if a != b || !strings.Contains(a, "Live music rehearsal") || !strings.Contains(a, "not a measurement") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1140-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	keys := []string{"title", "subtitle", "meter", "maxday", "avgdaily", "totaldose", "checklist", "top", "contributors", "quick", "quickhint", "minutes", "level", "quickresult", "try", "tryhint", "analyze", "urgent", "urgentbody", "limits", "estimated", "low", "moderate", "high", "very_high", "ok", "err", "allowed", "share", "cleaned", "batteryChecked", "protectionUsed", "quietBreaks", "dryStorage", "dose_over_100", "dose_over_200", "very_loud_entry", "protection_missing", "quiet_breaks_missing", "care_incomplete", "alerts", "missing", "none"}
	for _, key := range keys {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}

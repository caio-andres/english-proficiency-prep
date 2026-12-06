package exam

import "testing"

func TestRawToBand(t *testing.T) {
	e, _ := Get(IELTSAcademicID)
	cases := []struct {
		m        ModuleID
		raw, max int
		want     float64
	}{
		{Listening, 40, 40, 9},
		{Listening, 30, 40, 7},
		{Listening, 23, 40, 6},
		{Reading, 30, 40, 7},
		{Reading, 29, 40, 6.5},
		{Reading, 0, 40, 0},
		{Reading, 10, 13, 7}, // scaled: 10/13 of 40 ≈ 31
	}
	for _, c := range cases {
		got, ok := e.RawToBand(c.m, c.raw, c.max)
		if !ok || got != c.want {
			t.Errorf("%s %d/%d = %v (ok=%v), want %v", c.m, c.raw, c.max, got, ok, c.want)
		}
	}
	if _, ok := e.RawToBand(Writing, 5, 10); ok {
		t.Error("writing has no raw-score table and should report ok=false")
	}
}

func TestOverallRounding(t *testing.T) {
	cases := []struct {
		bands []float64
		want  float64
	}{
		{[]float64{6.5, 6.5, 5, 7}, 6.5},   // 6.25 rounds up to 6.5
		{[]float64{4, 3.5, 4, 4}, 4},       // 3.875 rounds up to 4
		{[]float64{6, 6, 6, 6.5}, 6},       // 6.125 rounds down
		{[]float64{7, 7, 7.5, 7.5}, 7.5},   // 7.25 rounds up to 7.5
		{[]float64{7.5, 7.5, 7.5, 8}, 7.5}, // 7.625 rounds down to 7.5
	}
	for _, c := range cases {
		if got := Overall(c.bands...); got != c.want {
			t.Errorf("Overall(%v) = %v, want %v", c.bands, got, c.want)
		}
	}
}

func TestCriteriaBandRoundsDown(t *testing.T) {
	cases := []struct {
		in   []float64
		want float64
	}{
		{[]float64{6, 6, 7, 7}, 6.5},
		{[]float64{6, 7, 7, 7}, 6.5}, // 6.75 never rounds up
		{[]float64{6, 6, 6, 7}, 6},   // 6.25 never rounds up
		{[]float64{7, 7, 7, 7}, 7},
	}
	for _, c := range cases {
		if got := CriteriaBand(c.in...); got != c.want {
			t.Errorf("CriteriaBand(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestWritingBandWeighsTask2Double(t *testing.T) {
	if got := WritingBand(5, 7); got != 6.5 { // 19/3 = 6.33
		t.Errorf("WritingBand(5, 7) = %v, want 6.5", got)
	}
	if got := WritingBand(7, 6); got != 6.5 { // 19/3
		t.Errorf("WritingBand(7, 6) = %v, want 6.5", got)
	}
}

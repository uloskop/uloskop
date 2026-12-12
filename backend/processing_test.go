package main

import (
	"math"
	"testing"
	"time"
)

func fptr(v float64) *float64 { return &v }

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestNetWeightStepAndSwarm(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Prague")
	if err != nil {
		t.Fatalf("load location: %v", err)
	}

	// May 15, 2025 12:00 Europe/Prague (swarm season + swarm hour)
	base := time.Date(2025, time.May, 15, 12, 0, 0, 0, loc).Unix()

	ts := []int64{
		base,
		base + 600,
		base + 1200,
		base + 1800,
		base + 2400,
	}
	// +10 kg super added at t+600, then +0.5 kg nectar, then -1.2 kg swarm at t+1800, then null, Wait let's keep 5 points:
	kg := []*float64{
		fptr(20.0),
		fptr(30.0), // +10.0 kg step (manipulace+)
		fptr(30.5), // +0.5 kg normal gain
		fptr(29.3), // -1.2 kg during May 12:30 -> roj?
		nil,        // missing reading preserved as null
	}

	net, events := netWeight(ts, kg, loc)
	if len(net) != 5 {
		t.Fatalf("expected 5 net points, got %d", len(net))
	}

	// Anchored at the end (offset = +10.0):
	// raw: 20.0, 30.0, 30.5, 29.3, nil
	// net before anchor: 20.0, 20.0, 20.5, 19.3, nil
	// net after +10.0 anchor: 30.0, 30.0, 30.5, 29.3, nil
	want := []*float64{fptr(30.0), fptr(30.0), fptr(30.5), fptr(29.3), nil}
	for i := range want {
		if want[i] == nil {
			if net[i] != nil {
				t.Fatalf("net[%d]: expected nil, got %v", i, *net[i])
			}
			continue
		}
		if net[i] == nil || !almostEqual(*net[i], *want[i], 1e-9) {
			t.Fatalf("net[%d]: expected %.3f, got %v", i, *want[i], net[i])
		}
	}

	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %+v", events)
	}
	if events[0].Kind != "manipulace+" || events[0].Delta != 10.0 || events[0].Ts != base+600 {
		t.Fatalf("unexpected event[0]: %+v", events[0])
	}
	if events[1].Kind != "roj?" || events[1].Delta != -1.2 || events[1].Ts != base+1800 {
		t.Fatalf("unexpected event[1]: %+v", events[1])
	}

	// Verify gap > 35 min does NOT trigger step removal.
	tsGap := []int64{base, base + 36*60}
	kgGap := []*float64{fptr(20.0), fptr(35.0)}
	netGap, evGap := netWeight(tsGap, kgGap, loc)
	if len(evGap) != 0 {
		t.Fatalf("expected no events over >35m gap, got %+v", evGap)
	}
	if *netGap[0] != 20.0 || *netGap[1] != 35.0 {
		t.Fatalf("expected unmodified net over gap, got %v, %v", *netGap[0], *netGap[1])
	}

	// Verify drop outside swarm months/hours does NOT report roj?.
	winter := time.Date(2025, time.January, 15, 12, 0, 0, 0, loc).Unix()
	_, evWinter := netWeight([]int64{winter, winter + 600}, []*float64{fptr(25.0), fptr(23.5)}, loc)
	if len(evWinter) != 0 {
		t.Fatalf("expected no swarm event in January, got %+v", evWinter)
	}
}

func TestDownsample(t *testing.T) {
	ts := []int64{100, 200, 300, 400, 500}
	col1 := []*float64{fptr(1.0), fptr(2.0), nil, fptr(4.0), fptr(5.0)}
	col2 := []*float64{nil, nil, fptr(10.0), nil, fptr(20.0)}

	// Unchanged when n <= maxPoints
	outTs, outCols := downsample(ts, [][]*float64{col1, col2}, 10)
	if len(outTs) != 5 || len(outCols[0]) != 5 {
		t.Fatalf("expected unchanged length 5, got %d", len(outTs))
	}

	// Downsample 5 points to max 3 -> step = ceil(5/3) = 2 -> chunks [0..2), [2..4), [4..5)
	dsTs, dsCols := downsample(ts, [][]*float64{col1, col2}, 3)
	if len(dsTs) != 3 {
		t.Fatalf("expected 3 chunks, got %d", len(dsTs))
	}
	if dsTs[0] != 150 || dsTs[1] != 350 || dsTs[2] != 500 {
		t.Fatalf("unexpected dsTs: %v", dsTs)
	}
	if dsCols[0][0] == nil || *dsCols[0][0] != 1.5 {
		t.Fatalf("expected col1[0]=1.5, got %v", dsCols[0][0])
	}
	if dsCols[0][1] == nil || *dsCols[0][1] != 4.0 {
		t.Fatalf("expected col1[1]=4.0 (ignoring nil), got %v", dsCols[0][1])
	}
	if dsCols[0][2] == nil || *dsCols[0][2] != 5.0 {
		t.Fatalf("expected col1[2]=5.0, got %v", dsCols[0][2])
	}
	// col2 chunk 0 is all nil -> must be nil
	if dsCols[1][0] != nil {
		t.Fatalf("expected col2[0]=nil, got %v", *dsCols[1][0])
	}
	if dsCols[1][1] == nil || *dsCols[1][1] != 10.0 {
		t.Fatalf("expected col2[1]=10.0, got %v", dsCols[1][1])
	}
}

func TestChangeOver(t *testing.T) {
	day := int64(24 * 3600)
	ts := []int64{1000, 1000 + 6*3600, 1000 + 20*3600}
	vals := []*float64{fptr(20.0), fptr(20.5), fptr(21.234)}

	// Span is 20h >= 12h (half of 24h) -> 21.234 - 20.0 = 1.23
	got := changeOver(ts, vals, day)
	if got == nil || *got != 1.23 {
		t.Fatalf("expected 1.23, got %v", got)
	}

	// Too short span: 6h < 12h -> nil
	shortTs := []int64{1000, 1000 + 6*3600}
	shortVals := []*float64{fptr(20.0), fptr(21.0)}
	if got := changeOver(shortTs, shortVals, day); got != nil {
		t.Fatalf("expected nil for short span, got %v", *got)
	}

	// Fewer than 2 non-null points -> nil
	if got := changeOver([]int64{1000, 1000 + day}, []*float64{nil, fptr(21.0)}, day); got != nil {
		t.Fatalf("expected nil for <2 points, got %v", *got)
	}
}

func TestBatteryPercent(t *testing.T) {
	if got := batteryPercent(nil); got != nil {
		t.Fatalf("expected nil for nil input, got %v", *got)
	}
	cases := []struct {
		v    float64
		want int
	}{
		{3.00, 0},
		{3.30, 0},
		{3.50, 5},
		{3.65, 15},
		{3.75, 30},
		{3.82, 45},
		{3.90, 60},
		{3.95, 68}, // midpoint between (3.90,60) and (4.00,75) = 67.5 -> 68
		{4.00, 75},
		{4.10, 90},
		{4.18, 100},
		{4.35, 100},
	}
	for _, tc := range cases {
		got := batteryPercent(fptr(tc.v))
		if got == nil || *got != tc.want {
			t.Errorf("batteryPercent(%.2f) = %v, want %d", tc.v, got, tc.want)
		}
	}
}

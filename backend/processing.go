package main

import (
	"math"
	"time"
)

const (
	stepKg      = 3.0
	maxStepGapS = 35 * 60
	swarmMinKg  = 0.8
)

type Event struct {
	Ts    int64   `json:"ts"`
	Delta float64 `json:"delta"`
	Kind  string  `json:"kind"`
}

func roundTo(x float64, decimals int) float64 {
	pow := math.Pow10(decimals)
	r := math.Round(x*pow) / pow
	if r == 0 {
		return 0
	}
	return r
}

func isSwarmTime(ts int64, loc *time.Location) bool {
	t := time.Unix(ts, 0).In(loc)
	m := t.Month()
	h := t.Hour()
	return m >= time.April && m <= time.July && h >= 9 && h <= 17
}

func netWeight(ts []int64, kg []*float64, loc *time.Location) ([]*float64, []Event) {
	n := len(ts)
	net := make([]*float64, n)
	events := make([]Event, 0)

	var (
		offset  float64
		hasPrev bool
		prevT   int64
		prevK   float64
	)

	for i := 0; i < n; i++ {
		if kg[i] == nil {
			continue
		}
		t := ts[i]
		k := *kg[i]

		if hasPrev && t-prevT <= maxStepGapS {
			d := k - prevK
			if math.Abs(d) >= stepKg {
				offset += d
				kind := "manipulace+"
				if d < 0 {
					kind = "manipulace-"
				}
				events = append(events, Event{
					Ts:    t,
					Delta: roundTo(d, 2),
					Kind:  kind,
				})
			} else if d > -stepKg && d <= -swarmMinKg && isSwarmTime(t, loc) {
				events = append(events, Event{
					Ts:    t,
					Delta: roundTo(d, 2),
					Kind:  "roj?",
				})
			}
		}

		v := k - offset
		net[i] = &v
		prevT = t
		prevK = k
		hasPrev = true
	}

	for i := range net {
		if net[i] != nil {
			v := roundTo(*net[i]+offset, 3)
			net[i] = &v
		}
	}

	return net, events
}

func downsample(ts []int64, cols [][]*float64, maxPoints int) ([]int64, [][]*float64) {
	n := len(ts)
	if n == 0 {
		outCols := make([][]*float64, len(cols))
		for i := range cols {
			outCols[i] = make([]*float64, 0)
		}
		return make([]int64, 0), outCols
	}
	if maxPoints <= 0 || n <= maxPoints {
		outTs := make([]int64, n)
		copy(outTs, ts)
		outCols := make([][]*float64, len(cols))
		for c := range cols {
			outCols[c] = make([]*float64, n)
			copy(outCols[c], cols[c])
		}
		return outTs, outCols
	}

	step := (n + maxPoints - 1) / maxPoints
	chunks := (n + step - 1) / step
	outTs := make([]int64, 0, chunks)
	outCols := make([][]*float64, len(cols))
	for c := range cols {
		outCols[c] = make([]*float64, 0, chunks)
	}

	for start := 0; start < n; start += step {
		end := start + step
		if end > n {
			end = n
		}
		cnt := end - start

		base := ts[start]
		var diffSum int64
		for i := start; i < end; i++ {
			diffSum += ts[i] - base
		}
		avgTs := base + int64(math.Round(float64(diffSum)/float64(cnt)))
		outTs = append(outTs, avgTs)

		for c := range cols {
			var sum float64
			var valid int
			for i := start; i < end; i++ {
				if cols[c][i] != nil {
					sum += *cols[c][i]
					valid++
				}
			}
			if valid == 0 {
				outCols[c] = append(outCols[c], nil)
			} else {
				v := roundTo(sum/float64(valid), 3)
				outCols[c] = append(outCols[c], &v)
			}
		}
	}

	return outTs, outCols
}

func changeOver(ts []int64, values []*float64, seconds int64) *float64 {
	lastIdx := -1
	for i := len(ts) - 1; i >= 0; i-- {
		if values[i] != nil {
			lastIdx = i
			break
		}
	}
	if lastIdx < 0 {
		return nil
	}

	lastT := ts[lastIdx]
	lastV := *values[lastIdx]
	cutoff := lastT - seconds

	firstIdx := -1
	count := 0
	for i := 0; i <= lastIdx; i++ {
		if values[i] != nil && ts[i] >= cutoff {
			if firstIdx < 0 {
				firstIdx = i
			}
			count++
		}
	}

	if count < 2 || firstIdx < 0 {
		return nil
	}
	if 2*(lastT-ts[firstIdx]) < seconds {
		return nil
	}

	diff := roundTo(lastV-*values[firstIdx], 2)
	return &diff
}

var batteryCurve = []struct {
	v float64
	p float64
}{
	{3.30, 0},
	{3.50, 5},
	{3.65, 15},
	{3.75, 30},
	{3.82, 45},
	{3.90, 60},
	{4.00, 75},
	{4.10, 90},
	{4.18, 100},
}

func batteryPercent(v *float64) *int {
	if v == nil {
		return nil
	}
	val := *v
	if val <= batteryCurve[0].v {
		z := 0
		return &z
	}
	last := batteryCurve[len(batteryCurve)-1]
	if val >= last.v {
		h := 100
		return &h
	}
	for i := 0; i < len(batteryCurve)-1; i++ {
		a, b := batteryCurve[i], batteryCurve[i+1]
		if val >= a.v && val <= b.v {
			frac := (val - a.v) / (b.v - a.v)
			p := int(math.Round(a.p + frac*(b.p-a.p)))
			return &p
		}
	}
	return nil
}

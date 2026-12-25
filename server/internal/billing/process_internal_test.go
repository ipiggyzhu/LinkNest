package billing

import (
	"math"
	"testing"
)

func TestAddSaturatesAtMaxInt64(t *testing.T) {
	values := map[int64]*usage{1: {up: math.MaxInt64 - 1}}
	add(values, 1, 2, 0)
	if got := values[1].up; got != math.MaxInt64 {
		t.Fatalf("add overflowed to %d, want %d", got, int64(math.MaxInt64))
	}
}

func TestSaturatingAddBoundaries(t *testing.T) {
	for _, tt := range []struct {
		name    string
		current int64
		delta   int64
		want    int64
	}{
		{name: "empty plus zero", current: 0, delta: 0, want: 0},
		{name: "negative delta ignored", current: 7, delta: -2, want: 7},
		{name: "negative current clamped", current: -1, delta: 0, want: 0},
		{name: "maximum plus one saturates", current: math.MaxInt64, delta: 1, want: math.MaxInt64},
		{name: "near maximum saturates", current: math.MaxInt64 - 1, delta: 2, want: math.MaxInt64},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := saturatingAdd(tt.current, tt.delta); got != tt.want {
				t.Fatalf("saturatingAdd(%d, %d) = %d, want %d", tt.current, tt.delta, got, tt.want)
			}
		})
	}
}

func TestScaleBytesBoundaries(t *testing.T) {
	tests := []struct {
		name        string
		value, rate float64
		want        int64
		valid       bool
	}{
		{name: "zero", value: 0, rate: 1, want: 0, valid: true},
		{name: "zero rate", value: math.MaxInt64, rate: 0, want: 0, valid: true},
		{name: "negative value", value: -1, rate: 1, want: 0},
		{name: "negative rate", value: 1, rate: -1, want: 0},
		{name: "max int64", value: float64(math.MaxInt64), rate: 1, want: math.MaxInt64, valid: true},
		{name: "largest float below int64 limit", value: math.Nextafter(float64(math.MaxInt64), 0), rate: 1,
			want: int64(math.Nextafter(float64(math.MaxInt64), 0)), valid: true},
		{name: "scaled above max int64", value: float64(math.MaxInt64), rate: 2, want: math.MaxInt64, valid: true},
		{name: "infinite value", value: math.Inf(1), rate: 1, want: 0},
		{name: "nan rate", value: 1, rate: math.NaN(), want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, valid := scaleBytes(tt.value, tt.rate)
			if got != tt.want || valid != tt.valid {
				t.Fatalf("scaleBytes(%v, %v) = (%d, %t), want (%d, %t)", tt.value, tt.rate, got, valid, tt.want, tt.valid)
			}
		})
	}
}

func TestProcessReportsRejectsNonPositiveBatch(t *testing.T) {
	for _, batch := range []int32{0, -1, math.MinInt32} {
		p := &Processor{batch: batch}
		if _, err := p.ProcessReports(t.Context()); err == nil {
			t.Errorf("ProcessReports with batch %d returned no error", batch)
		}
	}
}

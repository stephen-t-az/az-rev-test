package invoice

import (
	"testing"
)

func TestSubtotal(t *testing.T) {
	tests := []struct {
		name  string
		lines []Line
		want  int64
	}{
		{
			name:  "empty slice",
			lines: []Line{},
			want:  0,
		},
		{
			name:  "single item",
			lines: []Line{{SKU: "BOOK-1", Qty: 2, PriceCents: 1250}},
			want:  2500,
		},
		{
			name: "multiple items",
			lines: []Line{
				{SKU: "BOOK-1", Qty: 2, PriceCents: 1250},
				{SKU: "PEN-7", Qty: 10, PriceCents: 99},
			},
			want: 3490, // 2*1250 + 10*99 = 2500 + 990
		},
		{
			name: "three items",
			lines: []Line{
				{SKU: "A", Qty: 1, PriceCents: 100},
				{SKU: "B", Qty: 3, PriceCents: 200},
				{SKU: "C", Qty: 5, PriceCents: 50},
			},
			want: 950, // 100 + 600 + 250
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Subtotal(tc.lines)
			if got != tc.want {
				t.Errorf("Subtotal(%v) = %d; want %d", tc.lines, got, tc.want)
			}
		})
	}
}

func TestApplyDiscount(t *testing.T) {
	tests := []struct {
		name      string
		total     int64
		pct       int64
		want      int64
		wantPanic bool
	}{
		{
			name:  "0 percent",
			total: 1000,
			pct:   0,
			want:  1000,
		},
		{
			name:  "50 percent",
			total: 1000,
			pct:   50,
			want:  500,
		},
		{
			name:  "100 percent",
			total: 1000,
			pct:   100,
			want:  0,
		},
		{
			name:      "negative pct panics",
			total:     1000,
			pct:       -1,
			wantPanic: true,
		},
		{
			name:      "pct over 100 panics",
			total:     1000,
			pct:       101,
			wantPanic: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.wantPanic {
				defer func() {
					if r := recover(); r == nil {
						t.Errorf("ApplyDiscount(%d, %d) expected panic but did not panic", tc.total, tc.pct)
					}
				}()
				ApplyDiscount(tc.total, tc.pct)
				return
			}
			got := ApplyDiscount(tc.total, tc.pct)
			if got != tc.want {
				t.Errorf("ApplyDiscount(%d, %d) = %d; want %d", tc.total, tc.pct, got, tc.want)
			}
		})
	}
}
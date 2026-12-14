package shipping

import (
	"sync"
	"testing"
)

func TestZone(t *testing.T) {
	if got := Zone("Z3-12345"); got != "Z3" {
		t.Fatalf("Zone = %q", got)
	}
}

func TestRateCents(t *testing.T) {
	tests := []struct {
		zone    string
		grams   int
		want    int64
		wantErr bool
	}{
		// Z1 base=500, perKg=100
		{zone: "Z1", grams: 0, want: 500},      // 0 g → 0 started kg → base only
		{zone: "Z1", grams: 1000, want: 600},   // exactly 1 kg
		{zone: "Z1", grams: 1500, want: 700},   // 1.5 kg → ceiling = 2 kg
		// Z2 base=800, perKg=100
		{zone: "Z2", grams: 2500, want: 1100},  // 2.5 kg → ceiling = 3 kg → 800+300
		// unknown zone must return an error
		{zone: "ZX", grams: 1000, wantErr: true},
	}

	for _, tc := range tests {
		got, err := RateCents(tc.zone, tc.grams)
		if tc.wantErr {
			if err == nil {
				t.Errorf("RateCents(%q, %d): expected error, got nil (price=%d)", tc.zone, tc.grams, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("RateCents(%q, %d): unexpected error: %v", tc.zone, tc.grams, err)
			continue
		}
		if got != tc.want {
			t.Errorf("RateCents(%q, %d) = %d, want %d", tc.zone, tc.grams, got, tc.want)
		}
	}
}

// TestQuoteConcurrent exercises Quote and LastQuote from multiple goroutines
// simultaneously. Run with -race to verify the mutex protection.
func TestQuoteConcurrent(t *testing.T) {
	const workers = 20
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(n int) {
			defer wg.Done()
			orderID := "order-concurrent"
			_, _ = Quote(orderID, "Z1-00001", 1500)
			_, _ = LastQuote(orderID)
		}(i)
	}
	wg.Wait()
}

package loyalty

import (
	"sync"
	"testing"
)

// ---------------------------------------------------------------------------
// Redeem tests (finding fk-2f8837c8d03c & fk-235cf2b6a71e)
// ---------------------------------------------------------------------------

func TestRedeem_SufficientBalance(t *testing.T) {
	newBal, err := Redeem(100, 40)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if newBal != 60 {
		t.Fatalf("expected new balance 60, got %d", newBal)
	}
}

func TestRedeem_ExactBalance(t *testing.T) {
	newBal, err := Redeem(50, 50)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if newBal != 0 {
		t.Fatalf("expected new balance 0, got %d", newBal)
	}
}

func TestRedeem_InsufficientBalance(t *testing.T) {
	_, err := Redeem(30, 100)
	if err != ErrInsufficientPoints {
		t.Fatalf("expected ErrInsufficientPoints, got %v", err)
	}
}

func TestRedeem_ZeroCost(t *testing.T) {
	newBal, err := Redeem(50, 0)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if newBal != 50 {
		t.Fatalf("expected new balance 50, got %d", newBal)
	}
}

func TestRedeem_ZeroBalance_NonZeroCost(t *testing.T) {
	_, err := Redeem(0, 1)
	if err != ErrInsufficientPoints {
		t.Fatalf("expected ErrInsufficientPoints, got %v", err)
	}
}

// ---------------------------------------------------------------------------
// AddPoints / Balance concurrency tests (finding fk-e645ce26b817)
// ---------------------------------------------------------------------------

func resetBalances() {
	mu.Lock()
	defer mu.Unlock()
	balances = map[string]int64{}
}

func TestAddPoints_Basic(t *testing.T) {
	resetBalances()
	bal := AddPoints("alice", 1000) // 1000 cents → 100 points
	if bal != 100 {
		t.Fatalf("expected 100, got %d", bal)
	}
}

func TestBalance_Unknown(t *testing.T) {
	resetBalances()
	if b := Balance("nobody"); b != 0 {
		t.Fatalf("expected 0 for unknown customer, got %d", b)
	}
}

func TestAddPoints_Concurrent(t *testing.T) {
	resetBalances()
	const goroutines = 100
	const amountCents = 100 // 10 points each

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			AddPoints("concurrent_customer", amountCents)
		}()
	}
	wg.Wait()

	got := Balance("concurrent_customer")
	want := int64(goroutines * 10)
	if got != want {
		t.Fatalf("concurrent AddPoints: expected %d, got %d", want, got)
	}
}

func TestBalance_Concurrent(t *testing.T) {
	resetBalances()
	AddPoints("reader", 5000) // 500 points

	var wg sync.WaitGroup
	const readers = 50
	wg.Add(readers)
	for i := 0; i < readers; i++ {
		go func() {
			defer wg.Done()
			b := Balance("reader")
			if b != 500 {
				t.Errorf("concurrent Balance: expected 500, got %d", b)
			}
		}()
	}
	wg.Wait()
}

// ---------------------------------------------------------------------------
// RedeemPoints tests (finding fk-e2a428975a5a & fk-235cf2b6a71e)
// ---------------------------------------------------------------------------

func TestRedeemPoints_Sufficient(t *testing.T) {
	resetBalances()
	AddPoints("bob", 2000) // 200 points

	newBal, err := RedeemPoints("bob", 50)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if newBal != 150 {
		t.Fatalf("expected 150, got %d", newBal)
	}
	if got := Balance("bob"); got != 150 {
		t.Fatalf("stored balance: expected 150, got %d", got)
	}
}

func TestRedeemPoints_Insufficient(t *testing.T) {
	resetBalances()
	AddPoints("carol", 500) // 50 points

	_, err := RedeemPoints("carol", 200)
	if err != ErrInsufficientPoints {
		t.Fatalf("expected ErrInsufficientPoints, got %v", err)
	}
	// balance must be unchanged
	if got := Balance("carol"); got != 50 {
		t.Fatalf("balance should be unchanged at 50, got %d", got)
	}
}

func TestRedeemPoints_Concurrent(t *testing.T) {
	resetBalances()
	AddPoints("dave", 100_000) // 10 000 points

	const goroutines = 100
	const cost = 10

	var wg sync.WaitGroup
	wg.Add(goroutines)
	successCount := 0
	var mu2 sync.Mutex
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			_, err := RedeemPoints("dave", cost)
			if err == nil {
				mu2.Lock()
				successCount++
				mu2.Unlock()
			}
		}()
	}
	wg.Wait()

	expectedBalance := int64(10_000 - successCount*cost)
	if got := Balance("dave"); got != expectedBalance {
		t.Fatalf("after concurrent redemptions: expected %d, got %d", expectedBalance, got)
	}
}

// ---------------------------------------------------------------------------
// Integration: Points → AddPoints → RedeemPoints pipeline
// ---------------------------------------------------------------------------

func TestIntegration_PurchaseAndRedeem(t *testing.T) {
	resetBalances()

	// Customer makes a purchase of $50.00 (5000 cents)
	bal := AddPoints("eve", 5000) // 500 points
	if bal != 500 {
		t.Fatalf("after purchase: expected 500, got %d", bal)
	}

	// Redeem 100 points
	newBal, err := RedeemPoints("eve", 100)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if newBal != 400 {
		t.Fatalf("after redemption: expected 400, got %d", newBal)
	}

	// Try to redeem more than remaining balance
	_, err = RedeemPoints("eve", 500)
	if err != ErrInsufficientPoints {
		t.Fatalf("expected ErrInsufficientPoints, got %v", err)
	}

	// Balance must still be 400
	if got := Balance("eve"); got != 400 {
		t.Fatalf("balance after failed redemption: expected 400, got %d", got)
	}
}

// ---------------------------------------------------------------------------
// Tier tests (finding fk-c109f1af1437)
// ---------------------------------------------------------------------------

func TestTier(t *testing.T) {
	cases := []struct {
		points int64
		want   string
	}{
		{0, "bronze"},
		{249, "bronze"},
		{250, "silver"},
		{999, "silver"},
		{1000, "gold"},
		{1001, "gold"},
	}
	for _, tc := range cases {
		got := Tier(tc.points)
		if got != tc.want {
			t.Errorf("Tier(%d) = %q, want %q", tc.points, got, tc.want)
		}
	}
}
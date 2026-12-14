package billing

import "testing"

func TestFormatCents(t *testing.T) {
	cases := map[int64]string{0: "0.00", 5: "0.05", 1234: "12.34", -250: "-2.50"}
	for in, want := range cases {
		if got := FormatCents(in); got != want {
			t.Errorf("FormatCents(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestSetDiscountRejectsOutOfRange(t *testing.T) {
	var inv Invoice
	if err := inv.SetDiscount(101); err == nil {
		t.Fatal("SetDiscount(101) succeeded")
	}
}

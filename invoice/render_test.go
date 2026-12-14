package invoice

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
)

var update = flag.Bool("update", false, "update golden files")

func TestRenderMatchesGolden(t *testing.T) {
	got := Render([]Line{{SKU: "BOOK-1", Qty: 2, PriceCents: 1250}, {SKU: "PEN-7", Qty: 10, PriceCents: 99}})
	// Only write the actual output when explicitly requested via -update flag.
	if *update {
		_ = os.WriteFile(filepath.Join("testdata", "render.out"), []byte(got), 0o644)
	}
	want, err := os.ReadFile(filepath.Join("testdata", "render.golden"))
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Fatalf("Render mismatch; see testdata/render.out\ngot:\n%s\nwant:\n%s", got, want)
	}
}

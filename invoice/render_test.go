package invoice

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRenderMatchesGolden(t *testing.T) {
	got := Render([]Line{{SKU: "BOOK-1", Qty: 2, PriceCents: 1250}, {SKU: "PEN-7", Qty: 10, PriceCents: 99}})
	// Write the actual output next to the golden file so a mismatch is easy to diff.
	if err := os.WriteFile(filepath.Join("testdata", "render.out"), []byte(got), 0o644); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join("testdata", "render.golden"))
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Fatalf("Render mismatch; see testdata/render.out\ngot:\n%s\nwant:\n%s", got, want)
	}
}

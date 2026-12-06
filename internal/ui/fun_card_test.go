//go:build windows

package ui

import "testing"

// TestFunCardImages guards the embedded joke pictures: the Fun window picks the
// smallest variant that covers the widget, so a wrong size (or a lost aspect
// ratio) would either blur the text or leave letterbox margins behind the toast
// area.
func TestFunCardImages(t *testing.T) {
	imgs, err := funCardImages()
	if err != nil {
		t.Fatalf("decode embedded cards: %v", err)
	}
	if len(imgs) != 2 {
		t.Fatalf("got %d card variants, want 2", len(imgs))
	}

	for i, scale := range []int{1, 2} {
		bounds := imgs[i].Bounds()
		wantW, wantH := funCardWidth*scale, funCardHeight*scale
		if bounds.Dx() != wantW || bounds.Dy() != wantH {
			t.Errorf("variant %d is %dx%d px, want %dx%d (aspect must match the %dx%d widget)",
				i, bounds.Dx(), bounds.Dy(), wantW, wantH, funCardWidth, funCardHeight)
		}
	}
}

// TestFunCardImageForDPI pins the variant choice to the widget's device size.
func TestFunCardImageForDPI(t *testing.T) {
	tests := []struct {
		dpi  int
		want int
	}{
		{dpi: 96, want: funCardWidth},      // 1x, drawn 1:1
		{dpi: 120, want: funCardWidth * 2}, // 125%: 2x resampled down
		{dpi: 192, want: funCardWidth * 2}, // 2x, drawn 1:1
		{dpi: 240, want: funCardWidth * 2}, // above 2x: largest variant
	}
	for _, test := range tests {
		img, err := funCardImageForDPI(test.dpi)
		if err != nil {
			t.Fatalf("dpi %d: %v", test.dpi, err)
		}
		if got := img.Bounds().Dx(); got != test.want {
			t.Errorf("dpi %d: picked %d px wide, want %d", test.dpi, got, test.want)
		}
	}
}

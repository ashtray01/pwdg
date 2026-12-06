//go:build windows

package ui

import (
	"bytes"
	_ "embed"
	"image"
	_ "image/png"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lxn/walk"
)

// funCardPNG1x and funCardPNG2x are the Fun window's joke rendered as a
// picture. Typography — punctuation, spaces and line breaks — is fixed at
// render time, because a bitmap cannot be re-flowed the way a label can.
// Regenerate both with tools/gen-fun-card.py after editing the text there.
//
// Two variants exist so the text stays pixel-crisp when the bitmap is drawn 1:1:
// 1x at 96 DPI and 2x at 192 DPI. At the fraction scales in between the card
// picks the smallest variant that covers the widget and is resampled once.
//
//go:embed assets/fun-card.png
var funCardPNG1x []byte

//go:embed assets/fun-card@2x.png
var funCardPNG2x []byte

const (
	funCardWidth     = 416
	funCardHeight    = 190
	funToastDuration = 1600 * time.Millisecond

	funToastCopied = "Адрес скопирован"
	funToastFailed = "Не удалось скопировать адрес"
)

// The joke is Russian, so the toast is too; the rest of the UI stays English.
// Both card variants are decoded once per process, which keeps reopening the
// dialog cheap.
var (
	funCardOnce sync.Once
	funCardImgs []image.Image
	funCardErr  error
)

func funCardImages() ([]image.Image, error) {
	funCardOnce.Do(func() {
		for _, data := range [][]byte{funCardPNG1x, funCardPNG2x} {
			img, _, err := image.Decode(bytes.NewReader(data))
			if err != nil {
				funCardErr = err
				return
			}
			funCardImgs = append(funCardImgs, img)
		}
	})
	return funCardImgs, funCardErr
}

// funCardImageForDPI picks the smallest variant that still covers the widget in
// device pixels: 1:1 at 100% and 200% scaling, one downscale in between.
func funCardImageForDPI(dpi int) (image.Image, error) {
	imgs, err := funCardImages()
	if err != nil {
		return nil, err
	}
	wantW := walk.IntFrom96DPI(funCardWidth, dpi)
	best := imgs[len(imgs)-1]
	for _, img := range imgs {
		if img.Bounds().Dx() >= wantW {
			best = img
			break
		}
	}
	return best, nil
}

// funCard is the clickable picture that replaced the read-only text box in the
// Fun window. A click anywhere on it copies the TON address and flashes a short
// toast; nothing here opens a browser or follows a link.
type funCard struct {
	app    *App
	cw     *walk.CustomWidget
	bmp    *walk.Bitmap
	width  int
	height int

	okBrush   walk.Brush
	failBrush walk.Brush

	toastMessage string
	toastBrush   walk.Brush
	toastUntil   time.Time

	closed atomic.Bool
	onCopy func(ok bool)
}

func newFunCard(a *App, parent walk.Container, x, y, width, height int, onCopy func(ok bool)) (*funCard, error) {
	img, err := funCardImageForDPI(parent.DPI())
	if err != nil {
		return nil, err
	}
	bmp, err := walk.NewBitmapFromImage(img)
	if err != nil {
		return nil, err
	}

	c := &funCard{
		app:       a,
		bmp:       bmp,
		width:     width,
		height:    height,
		okBrush:   brush("#1f1f1f"),
		failBrush: brush("#8c1d18"),
		onCopy:    onCopy,
	}

	cw, err := walk.NewCustomWidgetPixels(parent, 0, c.paint)
	if err != nil {
		bmp.Dispose()
		return nil, err
	}
	c.cw = cw
	place(cw, x, y, width, height)

	cw.MouseUp().Attach(func(x, y int, button walk.MouseButton) {
		if button != walk.LeftButton || !c.hit(x, y) {
			return
		}
		c.copyAddress()
	})

	return c, nil
}

// hit reports whether a pointer position in pixels is inside the card. The
// widget has no pressed state, so only a release inside the picture counts as a
// click: dragging off the card cancels it.
func (c *funCard) hit(x, y int) bool {
	dpi := c.cw.DPI()
	return x >= 0 && y >= 0 &&
		x < walk.IntFrom96DPI(c.width, dpi) &&
		y < walk.IntFrom96DPI(c.height, dpi)
}

func (c *funCard) copyAddress() {
	err := c.app.host.Clipboard().SetSecret(tonAddress)
	if err != nil {
		c.showToast(funToastFailed, c.failBrush)
	} else {
		c.showToast(funToastCopied, c.okBrush)
	}
	if c.onCopy != nil {
		c.onCopy(err == nil)
	}
}

// showToast displays message for funToastDuration and repaints when it expires.
// The timer only marks the widget dirty: InvalidateRect is safe from another
// goroutine, and the repaint itself happens on the dialog's thread.
func (c *funCard) showToast(message string, b walk.Brush) {
	c.toastMessage = message
	c.toastBrush = b
	c.toastUntil = time.Now().Add(funToastDuration)
	c.invalidate()
	time.AfterFunc(funToastDuration, c.invalidate)
}

func (c *funCard) invalidate() {
	if c.closed.Load() || c.cw == nil {
		return
	}
	_ = c.cw.Invalidate()
}

// dispose releases the GDI objects owned by the card. It runs when the dialog
// that hosts the card is disposed, so reopening Fun does not leak bitmaps or
// brushes.
func (c *funCard) dispose() {
	if !c.closed.CompareAndSwap(false, true) {
		return
	}
	if c.bmp != nil {
		c.bmp.Dispose()
		c.bmp = nil
	}
	c.okBrush.Dispose()
	c.failBrush.Dispose()
}

func (c *funCard) paint(canvas *walk.Canvas, _ walk.Rectangle) error {
	dpi := canvas.DPI()
	card := walk.Rectangle{
		Width:  walk.IntFrom96DPI(c.width, dpi),
		Height: walk.IntFrom96DPI(c.height, dpi),
	}
	if c.bmp != nil {
		if err := canvas.DrawImageStretchedPixels(c.bmp, card); err != nil {
			return err
		}
	}
	return c.paintToast(canvas, card, dpi)
}

func (c *funCard) paintToast(canvas *walk.Canvas, card walk.Rectangle, dpi int) error {
	if c.toastMessage == "" || !time.Now().Before(c.toastUntil) {
		return nil
	}
	measured, _, err := canvas.MeasureTextPixels(c.toastMessage, c.app.fonts.uiBold,
		walk.Rectangle{Width: card.Width, Height: card.Height},
		walk.TextSingleLine|walk.TextNoPrefix)
	if err != nil {
		return err
	}
	height := walk.IntFrom96DPI(26, dpi)
	padding := walk.IntFrom96DPI(14, dpi)
	box := walk.Rectangle{
		X:      (card.Width - measured.Width) / 2,
		Y:      card.Height - height - walk.IntFrom96DPI(10, dpi),
		Width:  measured.Width + 2*padding,
		Height: height,
	}
	if err := canvas.FillRectanglePixels(c.toastBrush, box); err != nil {
		return err
	}
	return canvas.DrawTextPixels(c.toastMessage, c.app.fonts.uiBold, walk.RGB(255, 255, 255), box,
		walk.TextCenter|walk.TextVCenter|walk.TextSingleLine|walk.TextNoPrefix)
}

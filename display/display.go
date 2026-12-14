package display

import (
	"fmt"
	"image"
	"time"
	"unicode/utf8"

	"radxa-top-board/display/font"

	"github.com/warthog618/go-gpiocdev"
)

// The display is wired to the Raspberry Pi 5: its reset line is GPIO 23
// (header pin 16), and it talks over the I2C bus of header pins 3 and 5.
const (
	resetChip = "gpiochip0"
	resetLine = 23
	i2cBus    = "/dev/i2c-1"
)

// The size of the display, in pixels.
const (
	width  = 128
	height = 32
)

// Config is the [display] section of the configuration file.
type Config struct {
	Enabled    bool   `ini:"enabled"` // whether pages show when the service starts
	Rotate     bool   `ini:"rotate"`  // by 180°
	FTemp      bool   `ini:"f-temp"`  // in Fahrenheit
	Font       string `ini:"font"`    // file names in the fonts directory
	FontMedium string `ini:"font-medium"`
	FontLarge  string `ini:"font-large"`
}

// Item is a text element to render at a given position.
type Item struct {
	X, Y int
	Text string
}

// Page is a collection of items rendered together as one screen.
type Page []Item

// Display manages the SSD1306 display.
type Display struct {
	dev        *ssd1306
	cfg        Config
	smallFont  *font.Font // 3-row pages
	mediumFont *font.Font // 2-row pages
	largeFont  *font.Font // 1-row pages
	resetPin   *gpiocdev.Line
}

// New resets the display hardware, initializes the SSD1306 over
// I2C, and loads the PSF fonts from fontDir.
func New(cfg Config, fontDir string) (*Display, error) {
	// Reset the display via GPIO.
	rst, err := gpiocdev.RequestLine(resetChip, resetLine, gpiocdev.AsOutput(1))
	if err != nil {
		return nil, fmt.Errorf("reset GPIO: %w", err)
	}
	rst.SetValue(1)
	time.Sleep(time.Millisecond)
	rst.SetValue(0)
	time.Sleep(10 * time.Millisecond)
	rst.SetValue(1)
	time.Sleep(10 * time.Millisecond)

	// Open I2C and init SSD1306.
	dev, err := newSSD1306(i2cBus, width, height)
	if err != nil {
		rst.Close()
		return nil, fmt.Errorf("SSD1306: %w", err)
	}
	dev.clear() //nolint:errcheck

	// Load PSF fonts; medium and large fall back to small if unset or missing.
	small, err := font.Load(fontDir + "/" + cfg.Font)
	if err != nil {
		return nil, fmt.Errorf("load font: %w", err)
	}
	loadOpt := func(name string) *font.Font {
		if name == "" {
			return small
		}
		if f, err := font.Load(fontDir + "/" + name); err == nil {
			return f
		}
		return small
	}
	medium := loadOpt(cfg.FontMedium)
	large := loadOpt(cfg.FontLarge)

	return &Display{
		dev:        dev,
		cfg:        cfg,
		smallFont:  small,
		mediumFont: medium,
		largeFont:  large,
		resetPin:   rst,
	}, nil
}

// newImage returns a blank 128x32 grayscale image.
func (d *Display) newImage() *image.Gray {
	return image.NewGray(image.Rect(0, 0, width, height))
}

// Show sends the image to the display, optionally rotating 180°.
func (d *Display) Show(img *image.Gray) {
	out := img
	if d.cfg.Rotate {
		out = rotate180(img)
	}
	d.dev.display(imageToSSD1306(out, width, height)) //nolint:errcheck
}

// RenderImage renders a page to a grayscale image without displaying it.
// The font is chosen by row count, then stepped down if any item overflows.
func (d *Display) RenderImage(page Page) *image.Gray {
	fnt := d.smallFont
	for _, f := range d.fontsForPage(len(page)) {
		fnt = f
		if d.pageFits(page, f) {
			break
		}
	}
	img := d.newImage()
	for _, item := range page {
		fnt.DrawText(img, item.X, item.Y, item.Text)
	}
	return img
}

// fontsForPage returns fonts in descending size order starting from the
// preferred size for the given number of rows.
func (d *Display) fontsForPage(rows int) []*font.Font {
	switch {
	case rows == 1:
		return []*font.Font{d.largeFont, d.mediumFont, d.smallFont}
	case rows == 2:
		return []*font.Font{d.mediumFont, d.smallFont}
	default:
		return []*font.Font{d.smallFont}
	}
}

// pageFits reports whether every item in the page fits within the display width
// when rendered with fnt.
func (d *Display) pageFits(page Page, fnt *font.Font) bool {
	for _, item := range page {
		if item.X+utf8.RuneCountInString(item.Text)*fnt.Width > width {
			return false
		}
	}
	return true
}

// Animate displays a step-by-step transition from old to new. At each of the
// steps frames, out and in are applied to the respective images and the result
// is composited and shown. frameDelay is inserted between frames.
func (d *Display) Animate(old, new *image.Gray, out, in Mover, steps int, frameDelay time.Duration) {
	for step := 1; step <= steps; step++ {
		d.Show(overlayImages(out(old, step, steps), in(new, step, steps)))
		if step < steps {
			time.Sleep(frameDelay)
		}
	}
}

// Clear blanks the display.
func (d *Display) Clear() {
	d.dev.clear()
}

// Goodbye shows the shutdown screen for 2 seconds, then clears.
func (d *Display) Goodbye() {
	img := d.newImage()
	y := (height - d.largeFont.Height) / 2
	d.largeFont.DrawText(img, 0, y, "Goodbye ~")
	d.Show(img)
	time.Sleep(2 * time.Second)
	d.dev.clear() //nolint:errcheck
}

// Close releases hardware resources.
func (d *Display) Close() {
	d.dev.close() //nolint:errcheck
	d.resetPin.Close()
}

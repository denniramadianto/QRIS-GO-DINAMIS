// Package qrcodegen renders QR codes as PNG, SVG and terminal blocks,
// and can decode a QR code from an image file (PNG/JPEG).
package qrcodegen

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"strings"

	"github.com/makiuchi-d/gozxing"
	zxingqr "github.com/makiuchi-d/gozxing/qrcode"
	goqrcode "github.com/skip2/go-qrcode"
)

// PNG renders payload as a PNG image. Size is the pixel width/height.
// ec is the error-correction level: "L", "M" (default), "Q" or "H".
func PNG(payload string, size int, ec string) ([]byte, error) {
	level := goqrcode.Medium
	switch strings.ToUpper(ec) {
	case "L":
		level = goqrcode.Low
	case "Q":
		level = goqrcode.High
	case "H":
		level = goqrcode.Highest
	}
	qr, err := goqrcode.New(payload, level)
	if err != nil {
		return nil, err
	}
	return qr.PNG(size)
}

// PNGWithLogo renders payload as PNG with a centred logo (about 22% of
// the QR width, white padding). EC is raised to Q so the logo stays scannable.
func PNGWithLogo(payload, logoPath string, size int) ([]byte, error) {
	raw, err := PNG(payload, size, "Q")
	if err != nil {
		return nil, err
	}
	if logoPath == "" {
		return raw, nil
	}
	qrImg, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	logoFile, err := os.Open(logoPath)
	if err != nil {
		return nil, fmt.Errorf("logo tidak bisa dibuka: %w", err)
	}
	defer logoFile.Close()
	logoImg, _, err := image.Decode(logoFile)
	if err != nil {
		return nil, fmt.Errorf("logo bukan gambar PNG/JPEG yang valid: %w", err)
	}
	b := qrImg.Bounds()
	logoSize := b.Dx() * 22 / 100
	// White padding box behind the logo.
	pad := logoSize / 10
	x0 := (b.Dx() - logoSize) / 2
	y0 := (b.Dy() - logoSize) / 2
	out := image.NewRGBA(b)
	draw.Draw(out, b, qrImg, image.Point{}, draw.Src)
	// Scale the logo with nearest-neighbour via a simple draw.
	logoBounds := logoImg.Bounds()
	scaleX := float64(logoBounds.Dx()) / float64(logoSize)
	scaleY := float64(logoBounds.Dy()) / float64(logoSize)
	white := image.NewRGBA(image.Rect(0, 0, logoSize+2*pad, logoSize+2*pad))
	for yy := 0; yy < logoSize+2*pad; yy++ {
		for xx := 0; xx < logoSize+2*pad; xx++ {
			white.Set(xx, yy, image.White)
		}
	}
	draw.Draw(out, image.Rect(x0-pad, y0-pad, x0+logoSize+pad, y0+logoSize+pad), white, image.Point{}, draw.Src)
	for yy := 0; yy < logoSize; yy++ {
		for xx := 0; xx < logoSize; xx++ {
			sx := int(float64(xx) * scaleX)
			sy := int(float64(yy) * scaleY)
			out.Set(x0+xx, y0+yy, logoImg.At(logoBounds.Min.X+sx, logoBounds.Min.Y+sy))
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, out); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// SVG renders payload as a scalable vector image (no logo).
func SVG(payload string) (string, error) {
	qr, err := goqrcode.New(payload, goqrcode.Medium)
	if err != nil {
		return "", err
	}
	// go-qrcode has no SVG writer; build one from the bitmap.
	bmp := qr.Bitmap()
	n := len(bmp)
	var sb strings.Builder
	sb.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 `)
	fmt.Fprintf(&sb, "%d %d", n, n)
	sb.WriteString(`" shape-rendering="crispEdges">`)
	sb.WriteString(`<rect width="100%" height="100%" fill="white"/>`)
	for y, row := range bmp {
		for x, dark := range row {
			if dark {
				fmt.Fprintf(&sb, `<rect x="%d" y="%d" width="1" height="1" fill="black"/>`, x, y)
			}
		}
	}
	sb.WriteString("</svg>")
	return sb.String(), nil
}

// Terminal renders payload as half-block text lines (like the eSIM CLI),
// each pair of QR rows becoming one text row.
func Terminal(payload string) ([]string, error) {
	qr, err := goqrcode.New(payload, goqrcode.Medium)
	if err != nil {
		return nil, err
	}
	bmp := qr.Bitmap()
	n := len(bmp)
	var lines []string
	for i := 0; i < n; i += 2 {
		var sb strings.Builder
		top := bmp[i]
		var bot []bool
		if i+1 < n {
			bot = bmp[i+1]
		} else {
			bot = make([]bool, n)
		}
		for x := 0; x < n; x++ {
			switch {
			case top[x] && bot[x]:
				sb.WriteString("█")
			case top[x]:
				sb.WriteString("▀")
			case bot[x]:
				sb.WriteString("▄")
			default:
				sb.WriteString(" ")
			}
		}
		lines = append(lines, "    "+sb.String())
	}
	return lines, nil
}

// DecodeImage reads a QR code from a PNG/JPEG file and returns its content.
func DecodeImage(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return "", fmt.Errorf("gambar tidak bisa dibaca (pakai PNG/JPEG): %w", err)
	}
	return Decode(img)
}

// Decode reads a QR code from a decoded image.
func Decode(img image.Image) (string, error) {
	src := gozxing.NewLuminanceSourceFromImage(img)
	bmp, err := gozxing.NewBinaryBitmap(gozxing.NewHybridBinarizer(src))
	if err != nil {
		return "", err
	}
	qrReader := zxingqr.NewQRCodeReader()
	result, err := qrReader.Decode(bmp, nil)
	if err != nil {
		return "", fmt.Errorf("tidak ada QR code yang bisa dibaca di gambar ini: %w", err)
	}
	return result.GetText(), nil
}

package cli

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

// Lebar minimum agar QR teks (61 modul half-block + indent 4 +
// quiet zone kanan 4) bisa tampil tanpa terpotong.
const qrTextMinWidth = 73

// termWidth mengembalikan lebar terminal dalam kolom.
// Urutan: stdout (tempat menu/QR dicetak), lalu stdin, lalu fallback 80
// bila bukan TTY atau deteksi gagal. Nilai < 20 dianggap tidak valid
// dan ikut fallback 80.
func termWidth() int {
	for _, fd := range []int{int(os.Stdout.Fd()), int(os.Stdin.Fd())} {
		if w, _, err := term.GetSize(fd); err == nil && w >= 20 {
			return w
		}
	}
	return 80
}

// runeLen menghitung panjang string dalam rune (bukan byte),
// supaya "•", "→", "↑", "↓" dihitung 1 kolom.
func runeLen(s string) int { return len([]rune(s)) }

// trunc memotong s ke maksimal max rune. Bila dipotong, akhiran "…"
// dipakai supaya jelas ada yang terpotong. max < 1 -> "".
func trunc(s string, max int) string {
	if max < 1 {
		return ""
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max == 1 {
		return "…"
	}
	return string(r[:max-1]) + "…"
}

// wrapText membungkus s per kata ke lebar width (dalam rune).
// Kata yang lebih panjang dari width dipotong paksa supaya tidak ada
// baris yang melebihi width. Tidak pernah mengembalikan baris kosong.
func wrapText(s string, width int) []string {
	if width < 10 {
		width = 10
	}
	var out []string
	for _, para := range strings.Split(s, "\n") {
		if strings.TrimSpace(para) == "" {
			out = append(out, "")
			continue
		}
		var cur strings.Builder
		flush := func() {
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		}
		for _, word := range strings.Fields(para) {
			for runeLen(word) > width {
				flush()
				out = append(out, string([]rune(word)[:width]))
				word = string([]rune(word)[width:])
			}
			if cur.Len() == 0 {
				cur.WriteString(word)
				continue
			}
			if runeLen(cur.String())+1+runeLen(word) > width {
				flush()
				cur.WriteString(word)
			} else {
				cur.WriteString(" ")
				cur.WriteString(word)
			}
		}
		flush()
	}
	if len(out) == 0 {
		return []string{""}
	}
	return out
}

// say mencetak s ke stdout dengan bungkus per kata ke lebar terminal
// (untuk pesan menu yang selama ini memakai fmt.Println langsung).
func say(s string) {
	for _, ln := range wrapText(s, termWidth()) {
		fmt.Println(ln)
	}
}

// wrapPrint mencetak s ke c.Out dengan bungkus per kata ke lebar terminal.
func (c *CLI) wrapPrint(s string) {
	for _, ln := range wrapText(s, termWidth()) {
		fmt.Fprintln(c.Out, ln)
	}
}

// printField mencetak "label : value" dengan value dibungkus ke lebar
// terminal; baris lanjutan dijajarkan di bawah value.
func (c *CLI) printField(label, value string) {
	w := termWidth()
	prefix := "    " + label + " : "
	indent := strings.Repeat(" ", runeLen(prefix))
	lines := wrapText(value, w-runeLen(prefix))
	for i, ln := range lines {
		if i == 0 {
			fmt.Fprintln(c.Out, prefix+ln)
		} else {
			fmt.Fprintln(c.Out, indent+ln)
		}
	}
}

// headerLines mengembalikan baris header aplikasi yang sudah
// disesuaikan ke lebar w. Bila w < 40 tidak dipakai kotak sama sekali,
// hanya teks polos yang pendek.
func headerLines(w int) []string {
	if w < 40 {
		return []string{"QRIS-GO-DINAMIS", "Static → Dynamic"}
	}
	boxW := w
	if boxW > 59 {
		boxW = 59
	}
	inner := boxW - 2
	pad := func(s string) string {
		s = trunc(s, inner-2) // isi kotak = boxW-4 (2 sisi "║ " dan " ║")
		return "║ " + s + strings.Repeat(" ", inner-2-runeLen(s)) + " ║"
	}
	top := "╔" + strings.Repeat("═", boxW-2) + "╗"
	bot := "╚" + strings.Repeat("═", boxW-2) + "╝"
	return []string{
		top,
		pad("QRIS-GO-DINAMIS  •  CLI v1.0  •  Go"),
		pad("Static → Dynamic  •  web: localhost:8080"),
		pad("Termux / Windows / Linux / Mac"),
		bot,
	}
}

// printHeader mencetak header aplikasi menyesuaikan lebar terminal.
func printHeader() {
	for _, ln := range headerLines(termWidth()) {
		fmt.Println(ln)
	}
}

// qrTextFits melaporkan apakah QR teks muat di lebar terminal w.
func qrTextFits(w int) bool { return w >= qrTextMinWidth }

// Package cli implements the qris-go-dinamis command line: manual
// sub-commands for automation/bots, and an interactive menu (the main
// way to use it in Termux) when run without arguments.
package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/denniramadianto/qris-go-dinamis/internal/qrcodegen"
	"github.com/denniramadianto/qris-go-dinamis/internal/qris"
	"github.com/denniramadianto/qris-go-dinamis/internal/store"
)

// CLI holds shared state (the last parsed payload, the store, I/O).
type CLI struct {
	Store   *store.Store
	In      *bufio.Reader
	Out     io.Writer
	Last    *qris.Parsed
	LastSrc string
}

// New creates a CLI using stdin/stdout.
func New() (*CLI, error) {
	s, err := store.Load(store.DefaultPath())
	if err != nil {
		return nil, err
	}
	return &CLI{Store: s, In: bufio.NewReader(os.Stdin), Out: os.Stdout}, nil
}

func (c *CLI) printf(format string, a ...interface{}) {
	fmt.Fprintf(c.Out, format+"\n", a...)
}

// isPipe reports whether stdin is piped (not a TTY).
func isPipe() bool {
	fi, err := os.Stdin.Stat()
	return err == nil && (fi.Mode()&os.ModeCharDevice) == 0
}

// readLine reads one line from stdin.
func (c *CLI) readLine() (string, error) {
	line, err := c.In.ReadString('\n')
	return strings.TrimSpace(line), err
}

// ask prompts and returns the answer; def is used when the user just
// presses Enter. def is shown in [brackets].
func (c *CLI) ask(prompt, def string) string {
	if def != "" {
		fmt.Fprintf(c.Out, "[?] %s [%s]: ", prompt, def)
	} else {
		fmt.Fprintf(c.Out, "[?] %s: ", prompt)
	}
	line, _ := c.readLine()
	if line == "" {
		return def
	}
	return line
}

// askYesNo prompts with a y/n default.
func (c *CLI) askYesNo(prompt string, defYes bool) bool {
	def := "y/n"
	if defYes {
		def = "Y/n"
	} else {
		def = "y/N"
	}
	ans := strings.ToLower(c.ask(prompt, def))
	if ans == "" {
		return defYes
	}
	return ans == "y" || ans == "ya" || ans == "Y"
}

// PrintParsed prints the full parsed info, like the web Step 02 table.
func (c *CLI) PrintParsed(p *qris.Parsed) {
	c.printf("[✓] QRIS berhasil dibaca  •  CRC Valid (%s)", p.CRC)
	c.printf("    Merchant   : %s", p.Merchant)
	c.printf("    Kota       : %s", p.City)
	c.printf("    Kode Pos   : %s", p.Postal)
	c.printf("    MCC        : %s  %s", p.MCC, p.MCCName)
	c.printf("    Mata Uang  : %s", p.CurrencyN)
	c.printf("    Mode       : %s (%s)", p.Mode, p.ModeCode)
	if p.Amount != "" {
		c.printf("    Nominal    : Rp%s", p.Amount)
	}
	c.printf("    Issuer     : %s", p.Issuer)
	c.printf("    NMID       : %s  •  Kriteria: %s", p.NMID, p.Criteria)
	if p.Tip != "" {
		c.printf("    Fee/Tip    : %s (%s)", p.Tip, p.TipDesc)
	}
	c.printf("    Tag 62     : %s", tag62Summary(p))
}

// tag62Summary renders tag 62 subfields compactly.
func tag62Summary(p *qris.Parsed) string {
	if len(p.Tag62) == 0 {
		return "-"
	}
	keys := []string{"01", "02", "03", "04", "05", "06", "07", "08", "09"}
	var parts []string
	for _, k := range keys {
		if v, ok := p.Tag62[k]; ok {
			parts = append(parts, fmt.Sprintf("%s %s=%s", k, qris.Tag62Names[k], v))
		}
	}
	return strings.Join(parts, "  •  ")
}

// PromptSave asks to save after a successful parse (TTY only).
func (c *CLI) PromptSave(p *qris.Parsed, source string) {
	if isPipe() {
		return
	}
	if !c.askYesNo("Simpan QRIS ini? [Y/n]", true) {
		return
	}
	name := c.ask("Nama simpan", p.Merchant)
	for {
		if !c.Store.Exists(name) {
			break
		}
		c.printf("Nama %q sudah dipakai.", name)
		if c.askYesNo("Timpa (overwrite) yang lama?", false) {
			break
		}
		name = c.ask("Nama simpan (baru)", p.Merchant+" 2")
		if name == "" {
			name = p.Merchant + " 2"
		}
	}
	overwrite := c.Store.Exists(name)
	if err := c.Store.Add(p, name, source, overwrite); err != nil {
		c.printf("Gagal menyimpan: %v", err)
		return
	}
	c.printf("[✓] Tersimpan sebagai %q", name)
}

// ReadPayloadArg returns the payload from args, --image, or piped stdin.
func (c *CLI) ReadPayloadArg(args []string) (string, string, error) {
	for i, a := range args {
		if a == "--image" && i+1 < len(args) {
			text, err := qrcodegen.DecodeImage(args[i+1])
			if err != nil {
				return "", "", err
			}
			return text, "upload", nil
		}
		if strings.HasPrefix(a, "--image=") {
			text, err := qrcodegen.DecodeImage(strings.TrimPrefix(a, "--image="))
			if err != nil {
				return "", "", err
			}
			return text, "upload", nil
		}
	}
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			return a, "teks", nil
		}
	}
	if isPipe() {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return "", "", err
		}
		if s := strings.TrimSpace(string(data)); s != "" {
			return s, "teks", nil
		}
	}
	return "", "", fmt.Errorf("tidak ada payload. Tempel payload QRIS, atau pakai --image file.png")
}

// SaveOutputs writes PNG + SVG of payload to hasil/ and prints the paths.
func (c *CLI) SaveOutputs(p *qris.Parsed, logoPath string) {
	if err := os.MkdirAll("hasil", 0o755); err != nil {
		return
	}
	base := slug(p.Merchant) + "-" + amountSuffix(p)
	pngPath := filepath.Join("hasil", "qris-"+base+".png")
	pngBytes, err := qrcodegen.PNGWithLogo(p.Payload, logoPath, 512)
	if err == nil {
		_ = os.WriteFile(pngPath, pngBytes, 0o644)
		c.printf("    File: %s%s", pngPath, logoNote(logoPath))
	}
	svgPath := filepath.Join("hasil", "qris-"+base+".svg")
	if svg, err := qrcodegen.SVG(p.Payload); err == nil {
		_ = os.WriteFile(svgPath, []byte(svg), 0o644)
		c.printf("          %s (tanpa logo)", svgPath)
	}
}

func logoNote(logo string) string {
	if logo == "" {
		return "  (tanpa logo)"
	}
	return "  (dengan logo)"
}

func amountSuffix(p *qris.Parsed) string {
	if p.Amount != "" {
		return p.Amount
	}
	return "static"
}

func slug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "-")
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "qris"
	}
	return b.String()
}

// PrintQRResult prints a dynamic result: terminal QR + merchant + amount
// + full payload, like preview/terminal-preview.txt.
func (c *CLI) PrintQRResult(p *qris.Parsed) {
	c.printf("── Hasil: QRIS %s ──", p.Mode)
	lines, err := qrcodegen.Terminal(p.Payload)
	if err != nil {
		c.printf("Gagal membuat QR: %v", err)
		return
	}
	for _, ln := range lines {
		fmt.Fprintln(c.Out, ln)
	}
	c.printf("    %s", p.Merchant)
	if p.Amount != "" {
		c.printf("    Rp%s", formatAmount(p.Amount))
	}
	c.printf("    Mode: %s (%s)  •  Fee: Rp%s  •  CRC: %s ✓", p.Mode, p.ModeCode, feeAmount(p), p.CRC)
	c.printf("    Payload %s (%d karakter):", p.Mode, len(p.Payload))
	for i := 0; i < len(p.Payload); i += 65 {
		end := i + 65
		if end > len(p.Payload) {
			end = len(p.Payload)
		}
		c.printf("    %s", p.Payload[i:end])
	}
}

func feeAmount(p *qris.Parsed) string {
	if p.Tip == "02" {
		return formatAmount(p.FeeFixed)
	}
	if p.Tip == "03" {
		return p.FeePct + "%"
	}
	return "0"
}

// formatAmount adds thousand separators: 25000 -> 25.000
func formatAmount(s string) string {
	n, err := strconv.Atoi(s)
	if err != nil {
		return s
	}
	str := strconv.Itoa(n)
	var out []byte
	for i, ch := range str {
		if i > 0 && (len(str)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, byte(ch))
	}
	return string(out)
}

// nowStamp returns a compact timestamp for output file names.
func nowStamp() string { return time.Now().Format("20060102-150405") }

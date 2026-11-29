// Command qris-go-dinamis mengubah QRIS statis jadi dinamis — lokal,
// tanpa server, tanpa akun. Tanpa argumen: menu interaktif.
package main

import (
	"fmt"
	"os"

	"github.com/denniramadianto/qris-go-dinamis/internal/cli"
)

func main() {
	c, err := cli.New()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Gagal memulai:", err)
		os.Exit(1)
	}
	os.Exit(c.Run(os.Args[1:]))
}

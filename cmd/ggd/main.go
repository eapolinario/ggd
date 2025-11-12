package main

import (
	"fmt"
	"io"
	"os"
)

// hexDump writes a minimal xxd-like hex dump of r to w.
// Format per line:
//
//	8-hex-digit offset, colon, two spaces,
//	16 bytes as hex (grouped every 2 bytes with an extra space),
//	two spaces, then ASCII (printable 0x20-0x7e, otherwise '.').
func hexDump(r io.Reader, w io.Writer) error {
	var (
		offset uint64
		buf    [16]byte
	)

	for {
		n, err := io.ReadFull(r, buf[:])
		if err != nil {
			if err == io.EOF { // no data left
				break
			}
			if err == io.ErrUnexpectedEOF { // partial final chunk
				if n > 0 {
					printLine(w, offset, buf[:n])
					offset += uint64(n)
				}
				break
			}
			return err
		}
		printLine(w, offset, buf[:])
		offset += 16
	}
	return nil
}

func printLine(w io.Writer, offset uint64, b []byte) {
	fmt.Fprintf(w, "%08x:  ", offset)

	// Hex bytes, grouped every 2 with an extra space after the pair.
	for i := range 16 {
		if i < len(b) {
			fmt.Fprintf(w, "%02x", b[i])
		} else {
			fmt.Fprint(w, "  ")
		}
		if i%2 == 1 {
			fmt.Fprint(w, " ")
		}
	}

	fmt.Fprint(w, " ")
	// ASCII representation
	for i := range b {
		c := b[i]
		if c >= 0x20 && c <= 0x7e {
			fmt.Fprintf(w, "%c", c)
		} else {
			fmt.Fprint(w, ".")
		}
	}
	fmt.Fprint(w, "\n")
}

func main() {
	if err := hexDump(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "ggd:", err)
		os.Exit(1)
	}
}

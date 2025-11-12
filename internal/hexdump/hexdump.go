package hexdump

import (
	"fmt"
	"io"
)

// Dump writes a minimal xxd-like hex dump of r to w. The output is limited to
// limit bytes when limit > 0, otherwise the whole stream is emitted.
func Dump(r io.Reader, w io.Writer, limit int64) error {
	var (
		offset uint64
		buf    [16]byte
		total  int64
	)

	for {
		remaining := len(buf)
		if limit > 0 {
			if total >= limit {
				break
			}
			if int64(remaining) > limit-total {
				remaining = int(limit - total)
			}
		}

		n, err := io.ReadFull(r, buf[:remaining])
		if err != nil {
			if err == io.EOF {
				break
			}
			if err == io.ErrUnexpectedEOF {
				if n > 0 {
					total += int64(n)
					printLine(w, offset, buf[:n])
					offset += uint64(n)
				}
				break
			}
			return err
		}

		total += int64(n)
		printLine(w, offset, buf[:n])
		offset += uint64(n)
	}
	return nil
}

func printLine(w io.Writer, offset uint64, b []byte) {
	fmt.Fprintf(w, "%08x:  ", offset)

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

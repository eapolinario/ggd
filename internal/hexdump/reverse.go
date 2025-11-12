package hexdump

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
)

// Reverse parses a minimal xxd-like hex dump (as produced by Dump) from r and
// writes the reconstructed binary stream to w.
//
// Semantics:
// - Offsets must be monotonically non-decreasing across lines.
// - If a line's offset is greater than the number of bytes written so far,
//   zero bytes are emitted to pad up to that offset ("patch" behavior).
// - If a line's offset is less than the current output size, Reverse returns
//   an error (seeking backwards is unsupported on a stream output).
func Reverse(r io.Reader, w io.Writer) error {
	s := bufio.NewScanner(r)
	var written uint64
	lineNo := 0
	for s.Scan() {
		lineNo++
		line := s.Text()
		if len(line) == 0 {
			continue
		}
		if len(line) < 10 || line[8] != ':' || line[9] != ' ' {
			return fmt.Errorf("line %d: invalid prefix", lineNo)
		}

		// Parse 8-hex-digit offset.
		off, err := strconv.ParseUint(line[:8], 16, 32)
		if err != nil {
			return fmt.Errorf("line %d: invalid offset: %w", lineNo, err)
		}

		// Hex area is 16*2 chars plus 8 spaces = 40 chars, starting at index 10.
		if len(line) < 10+40 {
			return fmt.Errorf("line %d: too short to contain hex area", lineNo)
		}
		hexArea := line[10 : 10+40]

		// Parse up to 16 byte pairs, skipping the space every 2 bytes.
		var buf bytes.Buffer
		idx := 0
		for i := 0; i < 16; i++ {
			if idx+1 >= len(hexArea) {
				return fmt.Errorf("line %d: truncated hex area", lineNo)
			}
			c1, c2 := hexArea[idx], hexArea[idx+1]
			if c1 == ' ' && c2 == ' ' { // padding for missing bytes at end of line
				break
			}
			v, err := parseHexByte(c1, c2)
			if err != nil {
				return fmt.Errorf("line %d: invalid hex at pos %d: %w", lineNo, i, err)
			}
			buf.WriteByte(byte(v))
			idx += 2
			if i%2 == 1 {
				idx++ // skip separator space after every 2 bytes
			}
		}

		if uint64(off) < written {
			return fmt.Errorf("line %d: non-monotonic offset: %08x < %08x", lineNo, off, written)
		}
		// Pad with zeros if needed.
		for pad := uint64(off) - written; pad > 0; {
			chunk := pad
			if chunk > 4096 {
				chunk = 4096
			}
			zeros := make([]byte, chunk)
			if _, err := w.Write(zeros); err != nil {
				return err
			}
			written += chunk
			pad -= chunk
		}

		if buf.Len() > 0 {
			if _, err := w.Write(buf.Bytes()); err != nil {
				return err
			}
			written += uint64(buf.Len())
		}
	}
	if err := s.Err(); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

func parseHexByte(a, b byte) (uint8, error) {
	toNib := func(c byte) (uint8, bool) {
		switch {
		case c >= '0' && c <= '9':
			return uint8(c - '0'), true
		case c >= 'a' && c <= 'f':
			return uint8(c-'a') + 10, true
		case c >= 'A' && c <= 'F':
			return uint8(c-'A') + 10, true
		default:
			return 0, false
		}
	}
	lo, ok1 := toNib(a)
	hi, ok2 := toNib(b)
	if !ok1 || !ok2 {
		return 0, fmt.Errorf("not hex: %q%q", a, b)
	}
	return (lo << 4) | hi, nil
}

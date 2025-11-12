package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/peterbourgon/ff/v4"
	"github.com/peterbourgon/ff/v4/ffhelp"
)

// hexDump writes a minimal xxd-like hex dump of r to w.
// Format per line:
//
//	8-hex-digit offset, colon, two spaces,
//	16 bytes as hex (grouped every 2 bytes with an extra space),
//	two spaces, then ASCII (printable 0x20-0x7e, otherwise '.').
func hexDump(r io.Reader, w io.Writer, limit int64) error {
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

func programName() string {
	return filepath.Base(os.Args[0])
}

func main() {
	fs := ff.NewFlagSet(programName())
	var (
		limit = fs.Int64Long("limit", 0, "Limit the number of bytes to read from input (0 means no limit)")
	)
	ggdCommand := &ff.Command{
		Name:      programName(),
		Usage:     fmt.Sprintf("%s [flags] [file]", programName()),
		ShortHelp: "A simple hex dump utility.",
		LongHelp:  "A simple hex dump utility that reads from a file or stdin and outputs a hex dump to stdout.",
		Flags:     fs,
		Exec: func(ctx context.Context, args []string) error {
			reader, err := inputReader(args)
			if err != nil {
				return err
			}
			defer reader.Close()

			return hexDump(reader, os.Stdout, *limit)
		},
	}

	if err := ggdCommand.ParseAndRun(context.Background(), os.Args[1:]); err != nil {
		if errors.Is(err, ff.ErrHelp) {
			fmt.Fprintf(os.Stderr, "%s\n", ffhelp.Command(ggdCommand))
			os.Exit(0)
		}
		fmt.Fprintf(os.Stderr, "%s: %v\n", programName(), err)
		os.Exit(1)
	}

}

func inputReader(args []string) (io.ReadCloser, error) {
	switch len(args) {
	case 0:
		return io.NopCloser(os.Stdin), nil
	case 1:
		if args[0] == "-" {
			return io.NopCloser(os.Stdin), nil
		}
		file, err := os.Open(args[0])
		if err != nil {
			return nil, err
		}
		return file, nil
	default:
		return nil, fmt.Errorf("unexpected argument: %s", args[1])
	}
}

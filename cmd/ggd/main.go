package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/eapolinario/ggd/internal/hexdump"
	"github.com/peterbourgon/ff/v4"
	"github.com/peterbourgon/ff/v4/ffhelp"
)

func programName() string {
	return filepath.Base(os.Args[0])
}

func main() {
	fs := ff.NewFlagSet(programName())
	var (
		limit        = fs.Int64Long("limit", 0, "Limit the number of bytes to read from input (0 means no limit)")
		reverseLong  = fs.BoolLong("reverse", "Reverse operation: convert a hexdump back to binary (like xxd -r)")
		reverseShort = fs.BoolShort('r', "(alias for --reverse)")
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

			if *reverseLong || *reverseShort {
				return hexdump.Reverse(reader, os.Stdout)
			}
			return hexdump.Dump(reader, os.Stdout, *limit)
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

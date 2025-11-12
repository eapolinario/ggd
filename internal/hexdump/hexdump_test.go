package hexdump

import (
	"bytes"
	"errors"
	"testing"
)

// mkSeq returns a byte slice with values 0x00, 0x01, ... up to n-1.
func mkSeq(n int) []byte {
	b := make([]byte, n)
	for i := range n {
		b[i] = byte(i)
	}
	return b
}

func TestDump(t *testing.T) {
	// Hard-coded expected strings for well-defined cases to validate formatting.
	exp16 := "00000000: 0001 0203 0405 0607 0809 0a0b 0c0d 0e0f  ................\n"
	exp32 := exp16 + "00000010: 1011 1213 1415 1617 1819 1a1b 1c1d 1e1f  ................\n"

	tests := []struct {
		name       string
		data       []byte
		limit      int64
		expected   string
		usePrinter bool // build expected with printLine for partial line padding
	}{
		{name: "empty", data: mkSeq(0), limit: 0, expected: ""},
		{name: "one-full-block-16", data: mkSeq(16), limit: 0, expected: exp16},
		{name: "two-blocks-32", data: mkSeq(32), limit: 0, expected: exp32},
		{name: "limit-16", data: mkSeq(32), limit: 16, expected: exp16},
		// Partial final block: generate expected using printLine to avoid brittle spacing
		{name: "partial-20", data: mkSeq(20), limit: 0, usePrinter: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got bytes.Buffer
			if err := Dump(bytes.NewReader(tc.data), &got, tc.limit); err != nil {
				t.Fatalf("Dump() error = %v", err)
			}

			want := tc.expected
			if tc.usePrinter {
				var exp bytes.Buffer
				offset := uint64(0)
				for i := 0; i < len(tc.data); i += 16 {
					end := min(i+16, len(tc.data))
					printLine(&exp, offset, tc.data[i:end])
					offset += uint64(end - i)
				}
				want = exp.String()
			}

			if got.String() != want {
				t.Fatalf("Dump() output mismatch.\nGot:\n%q\nWant:\n%q", got.String(), want)
			}
		})
	}
}

type errReader struct{ err error }

func (e *errReader) Read(p []byte) (int, error) { return 0, e.err }

func TestDump_ErrorPropagation(t *testing.T) {
	boom := errors.New("boom")
	var out bytes.Buffer
	if err := Dump(&errReader{err: boom}, &out, 0); err != boom {
		t.Fatalf("Dump() error = %v, want %v", err, boom)
	}
	if out.Len() != 0 {
		t.Fatalf("Dump() wrote output on error, got %d bytes", out.Len())
	}
}

package hexdump

import (
	"bytes"
	"errors"
	"fmt"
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

func TestDump_OneMegabyte(t *testing.T) {
	// Generate 1 MiB of data.
	const size = 1 << 20 // 1,048,576 bytes
	data := mkSeq(size)

	var got bytes.Buffer
	if err := Dump(bytes.NewReader(data), &got, 0); err != nil {
		t.Fatalf("Dump() error = %v", err)
	}

	// Determine the length of a single full line programmatically to avoid
	// brittle assumptions in case formatting changes.
	var one bytes.Buffer
	printLine(&one, 0, data[:16])
	lineLen := one.Len()

	// For 1 MiB input we should have exactly size/16 lines, all full.
	lines := size / 16
	wantLen := lineLen * lines
	if got.Len() != wantLen {
		t.Fatalf("Dump() output length = %d, want %d", got.Len(), wantLen)
	}

	// Sanity-check the first and last line offsets.
	// First line must start with "00000000: ".
	if !bytes.HasPrefix(got.Bytes(), []byte("00000000: ")) {
		t.Fatalf("Dump() does not start with expected offset prefix")
	}

	// Last line must start at offset size-16.
	lastPrefix := fmt.Sprintf("%08x: ", uint64(size-16))
	startLast := (lines - 1) * lineLen
	if startLast < 0 || startLast >= got.Len() {
		t.Fatalf("internal error: computed last line start out of range: %d", startLast)
	}
	if !bytes.HasPrefix(got.Bytes()[startLast:], []byte(lastPrefix)) {
		t.Fatalf("Dump() last line prefix mismatch. Got %q, want prefix %q",
			got.Bytes()[startLast:startLast+len(lastPrefix)], lastPrefix)
	}

	// Validate a line in the middle of the output to ensure offsets and
	// contents are correct for the middle of a large stream.
	midOffset := size / 2 // 0x00080000
	midLineIdx := midOffset / 16
	startMid := midLineIdx * lineLen
	if startMid < 0 || startMid+lineLen > got.Len() {
		t.Fatalf("internal error: computed middle line slice out of range: %d..%d of %d", startMid, startMid+lineLen, got.Len())
	}

	// Build the expected middle line using printLine and the corresponding bytes.
	var mid bytes.Buffer
	printLine(&mid, uint64(midLineIdx*16), data[midLineIdx*16:midLineIdx*16+16])
	expectedMid := mid.Bytes()
	actualMid := got.Bytes()[startMid : startMid+lineLen]
	if !bytes.Equal(actualMid, expectedMid) {
		t.Fatalf("Dump() middle line mismatch.\nGot:  %q\nWant: %q", actualMid, expectedMid)
	}
}

func TestReverse_RoundTrip32(t *testing.T) {
	in := mkSeq(32)
	var dump bytes.Buffer
	if err := Dump(bytes.NewReader(in), &dump, 0); err != nil {
		t.Fatalf("Dump() error = %v", err)
	}
	var out bytes.Buffer
	if err := Reverse(&dump, &out); err != nil {
		t.Fatalf("Reverse() error = %v", err)
	}
	if !bytes.Equal(out.Bytes(), in) {
		t.Fatalf("Reverse() round-trip mismatch")
	}
}

func TestReverse_RoundTrip_OneMegabyte(t *testing.T) {
	const size = 1 << 20
	in := mkSeq(size)
	var dump bytes.Buffer
	if err := Dump(bytes.NewReader(in), &dump, 0); err != nil {
		t.Fatalf("Dump() error = %v", err)
	}
	var out bytes.Buffer
	if err := Reverse(&dump, &out); err != nil {
		t.Fatalf("Reverse() error = %v", err)
	}
	if !bytes.Equal(out.Bytes(), in) {
		t.Fatalf("Reverse() round-trip mismatch for 1MiB input")
	}
}

func TestReverse_OffsetPadding(t *testing.T) {
	var dump bytes.Buffer
	// First line starts at offset 16 (0x10) with 10 bytes 0x11..0x1a
	data1 := []byte{0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17, 0x18, 0x19, 0x1a}
	printLine(&dump, 16, data1)
	// Second line at offset 40 (0x28) with 3 bytes 0xaa..0xac
	data2 := []byte{0xaa, 0xab, 0xac}
	printLine(&dump, 40, data2)

	var out bytes.Buffer
	if err := Reverse(&dump, &out); err != nil {
		t.Fatalf("Reverse() error = %v", err)
	}

	want := make([]byte, 43)
	// bytes 0..15 remain 0x00
	copy(want[16:16+len(data1)], data1)
	// bytes 26..39 remain 0x00
	copy(want[40:40+len(data2)], data2)

	if !bytes.Equal(out.Bytes(), want) {
		t.Fatalf("Reverse() output mismatch with padding")
	}
}

func TestReverse_NonMonotonicOffset(t *testing.T) {
	var dump bytes.Buffer
	printLine(&dump, 16, []byte{0x01})
	printLine(&dump, 8, []byte{0x02}) // goes backwards
	var out bytes.Buffer
	if err := Reverse(&dump, &out); err == nil {
		t.Fatalf("Reverse() expected error on non-monotonic offsets, got nil")
	}
}

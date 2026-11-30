package codeexec

import (
	"strings"
	"testing"
)

func TestLimitedBuffer_CapsOutput(t *testing.T) {
	buf := newLimitedBuffer(16)

	n, err := buf.Write([]byte("0123456789"))
	if err != nil || n != 10 {
		t.Fatalf("unexpected first write: n=%d err=%v", n, err)
	}
	n, err = buf.Write([]byte("abcdefghij"))
	if err != nil || n != 10 {
		t.Fatalf("unexpected second write: n=%d err=%v", n, err)
	}
	n, err = buf.Write([]byte("extra"))
	if err != nil || n != 5 {
		t.Fatalf("unexpected third write: n=%d err=%v", n, err)
	}

	got := buf.String()
	if !strings.HasPrefix(got, "0123456789abcdef\n...[truncated 9 bytes]") {
		t.Fatalf("unexpected limitedBuffer output: %q", got)
	}
	if buf.buf.Len() != 16 {
		t.Fatalf("expected underlying buffer capped at 16 bytes, got %d", buf.buf.Len())
	}
}

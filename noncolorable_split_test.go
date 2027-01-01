package colorable

import (
	"bytes"
	"testing"
)

func TestNonColorableSplitWrites(t *testing.T) {
	for _, text := range []string{
		"a\x1b[31mb\x1b[0mc",
		"a\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\b",
		"a\x1b]0;window title\ab",
		"a\x1b(Bb",
		"a\x1bPz$rg\x1b\\b",
		"hello",
	} {
		var want bytes.Buffer
		if _, err := NewNonColorable(&want).Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
		for split := 0; split <= len(text); split++ {
			var got bytes.Buffer
			w := NewNonColorable(&got)
			for _, chunk := range []string{text[:split], text[split:]} {
				n, err := w.Write([]byte(chunk))
				if err != nil || n != len(chunk) {
					t.Fatalf("Write(%q) split %d chunk %q = %d, %v", text, split, chunk, n, err)
				}
			}
			if got.String() != want.String() {
				t.Errorf("Write(%q) split %d = %q, want %q", text, split, got.String(), want.String())
			}
		}
		// Byte-at-a-time writes must give the same result too.
		var got bytes.Buffer
		w := NewNonColorable(&got)
		for i := 0; i < len(text); i++ {
			if _, err := w.Write([]byte{text[i]}); err != nil {
				t.Fatal(err)
			}
		}
		if got.String() != want.String() {
			t.Errorf("Write(%q) byte-at-a-time = %q, want %q", text, got.String(), want.String())
		}
	}
}

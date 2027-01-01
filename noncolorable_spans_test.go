package colorable

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func BenchmarkNonColorableSpans(b *testing.B) {
	for _, tc := range []struct{ name, text string }{
		{"Short", "hello world\n"}, {"Large", strings.Repeat("x", 4096)},
		{"Mixed", strings.Repeat("x", 4096) + "\x1b[0m"},
		{"Dense", strings.Repeat("hello\x1b[31mworld\x1b[0m", 256)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			w := NewNonColorable(io.Discard)
			data := []byte(tc.text)
			b.SetBytes(int64(len(data)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				w.Write(data)
			}
		})
	}
}

func FuzzNonColorableSpans(f *testing.F) {
	for _, s := range []string{"", "hello\xff", "\x1b", "\x1b[", "a\x1b[31mb\x1b[0mc", "\x1b]0;title\a", "a\x1b!b", "\x1b[123@xyz"} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		var got, want bytes.Buffer
		n, e := NewNonColorable(&got).Write(data)
		rn, re := (&referenceNonColorable{out: &want}).Write(data)
		if n != rn || e != re || !bytes.Equal(got.Bytes(), want.Bytes()) {
			t.Fatalf("input=%q got=(%q,%d,%v) want=(%q,%d,%v)", data, got.Bytes(), n, e, want.Bytes(), rn, re)
		}
	})
}

// Keep a buffered implementation of the same escape-sequence
// stripping rules as a differential fuzz oracle.
type referenceNonColorable struct{ out io.Writer }

func (w *referenceNonColorable) Write(data []byte) (n int, err error) {
	er := bytes.NewReader(data)
	var plaintext bytes.Buffer
loop:
	for {
		c1, err := er.ReadByte()
		if err != nil {
			plaintext.WriteTo(w.out)
			break loop
		}
		if c1 != 0x1b {
			plaintext.WriteByte(c1)
			continue
		}
		_, err = plaintext.WriteTo(w.out)
		if err != nil {
			break loop
		}
		c2, err := er.ReadByte()
		if err != nil {
			break loop
		}
		switch {
		case c2 == 0x5b:
			for {
				c, err := er.ReadByte()
				if err != nil {
					break loop
				}
				if 0x40 <= c && c <= 0x7e {
					break
				}
			}
		case c2 == ']' || c2 == 'P' || c2 == 'X' || c2 == '^' || c2 == '_':
			for {
				c, err := er.ReadByte()
				if err != nil {
					break loop
				}
				if c2 == ']' && c == 0x07 {
					break
				}
				if c == 0x1b {
					c3, err := er.ReadByte()
					if err != nil {
						break loop
					}
					if c3 != '\\' {
						er.UnreadByte()
						er.UnreadByte()
					}
					break
				}
			}
		case 0x20 <= c2 && c2 <= 0x2f:
			for {
				c, err := er.ReadByte()
				if err != nil {
					break loop
				}
				if c < 0x20 || 0x2f < c {
					if c < 0x30 || 0x7e < c {
						er.UnreadByte()
					}
					break
				}
			}
		}
	}

	return len(data), nil
}

func TestNonColorableStringSequences(t *testing.T) {
	cases := []struct{ in, want string }{
		{"a\x1b]0;window title\ab", "ab"},
		{"a\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\b", "alinkb"},
		{"a\x1bPz$rg\x1b\\b", "ab"},
		{"a\x1b_Gi=1;payload\x1b\\b", "ab"},
		{"a\x1b(Bb", "ab"},
		{"a\x1b]0;unterminated", "a"},
		{"a\x1b[200~paste\x1b[201~b", "apasteb"},
	}
	for _, tc := range cases {
		var buf bytes.Buffer
		n, err := NewNonColorable(&buf).Write([]byte(tc.in))
		if err != nil || n != len(tc.in) {
			t.Fatalf("Write(%q) = %d, %v", tc.in, n, err)
		}
		if buf.String() != tc.want {
			t.Errorf("Write(%q) = %q, want %q", tc.in, buf.String(), tc.want)
		}
	}
}

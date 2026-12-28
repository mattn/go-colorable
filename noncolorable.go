package colorable

import (
	"bytes"
	"io"
)

// NonColorable holds writer but removes escape sequence.
type NonColorable struct {
	out io.Writer
}

// NewNonColorable returns new instance of Writer which removes escape sequence from Writer.
func NewNonColorable(w io.Writer) io.Writer {
	return &NonColorable{out: w}
}

// Write removes escape sequences and writes the remaining data to the underlying writer.
// The returned count includes escape sequences consumed before an error.
func (w *NonColorable) Write(data []byte) (n int, err error) {
	for offset := 0; offset < len(data); {
		escape := bytes.IndexByte(data[offset:], 0x1b)
		if escape < 0 {
			n, err := w.out.Write(data[offset:])
			if n < len(data)-offset && err == nil {
				err = io.ErrShortWrite
			}
			return offset + n, err
		}
		if escape > 0 {
			n, err := w.out.Write(data[offset : offset+escape])
			if n < escape && err == nil {
				err = io.ErrShortWrite
			}
			if err != nil {
				return offset + n, err
			}
		}
		offset += escape + 1
		if offset == len(data) {
			break
		}
		c2 := data[offset]
		offset++
		switch {
		case c2 == 0x5b: // CSI: parameters/intermediates, then a final byte.
			for offset < len(data) {
				c := data[offset]
				offset++
				if 0x40 <= c && c <= 0x7e {
					break
				}
			}
		case c2 == ']' || c2 == 'P' || c2 == 'X' || c2 == '^' || c2 == '_':
			// OSC/DCS/SOS/PM/APC string sequences, ended by ST (ESC \\)
			// or, for OSC, BEL. An unterminated sequence consumes the
			// rest of the input, like an unterminated CSI above.
			for offset < len(data) {
				c := data[offset]
				if c2 == ']' && c == 0x07 {
					offset++
					break
				}
				if c == 0x1b {
					if offset+1 < len(data) && data[offset+1] == '\\' {
						offset += 2
					}
					// A lone ESC aborts the sequence and is
					// reprocessed as the start of the next one.
					break
				}
				offset++
			}
		case 0x20 <= c2 && c2 <= 0x2f:
			// nF sequence: intermediate bytes, then a final byte.
			for offset < len(data) && 0x20 <= data[offset] && data[offset] <= 0x2f {
				offset++
			}
			if offset < len(data) && 0x30 <= data[offset] && data[offset] <= 0x7e {
				offset++
			}
		}
	}

	return len(data), nil
}

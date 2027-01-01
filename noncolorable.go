package colorable

import (
	"bytes"
	"io"
)

// NonColorable holds writer but removes escape sequence.
type NonColorable struct {
	out io.Writer
	// rest holds an incomplete escape sequence at the end of the
	// previous Write, to be completed by the next one.
	rest []byte
}

// NewNonColorable returns new instance of Writer which removes escape sequence from Writer.
func NewNonColorable(w io.Writer) io.Writer {
	return &NonColorable{out: w}
}

// Write removes escape sequences and writes the remaining data to the underlying writer.
// The returned count includes escape sequences consumed before an error.
// An escape sequence split across Write calls is buffered until it is
// completed by a later Write, like the Windows writer does.
func (w *NonColorable) Write(data []byte) (n int, err error) {
	origLen := len(data)
	prefix := len(w.rest)
	if prefix > 0 {
		combined := make([]byte, 0, prefix+len(data))
		combined = append(combined, w.rest...)
		combined = append(combined, data...)
		data = combined
		w.rest = nil
	}
	// consumed maps an offset in data (which may include the buffered
	// prefix) back to a count of bytes from the caller's slice.
	consumed := func(offset int) int {
		if offset <= prefix {
			return 0
		}
		if offset-prefix > origLen {
			return origLen
		}
		return offset - prefix
	}
	// incomplete buffers the escape sequence starting at start and
	// reports the whole input as consumed.
	incomplete := func(start int) (int, error) {
		w.rest = append(w.rest[:0], data[start:]...)
		return origLen, nil
	}

	for offset := 0; offset < len(data); {
		escape := bytes.IndexByte(data[offset:], 0x1b)
		if escape < 0 {
			n, err := w.out.Write(data[offset:])
			if n < len(data)-offset && err == nil {
				err = io.ErrShortWrite
			}
			return consumed(offset + n), err
		}
		if escape > 0 {
			n, err := w.out.Write(data[offset : offset+escape])
			if n < escape && err == nil {
				err = io.ErrShortWrite
			}
			if err != nil {
				return consumed(offset + n), err
			}
		}
		start := offset + escape
		offset = start + 1
		if offset == len(data) {
			return incomplete(start)
		}
		c2 := data[offset]
		offset++
		switch {
		case c2 == 0x5b: // CSI: parameters/intermediates, then a final byte.
			for {
				if offset == len(data) {
					return incomplete(start)
				}
				c := data[offset]
				offset++
				if 0x40 <= c && c <= 0x7e {
					break
				}
			}
		case c2 == ']' || c2 == 'P' || c2 == 'X' || c2 == '^' || c2 == '_':
			// OSC/DCS/SOS/PM/APC string sequences, ended by ST (ESC \\)
			// or, for OSC, BEL.
			for {
				if offset == len(data) {
					return incomplete(start)
				}
				c := data[offset]
				if c2 == ']' && c == 0x07 {
					offset++
					break
				}
				if c == 0x1b {
					if offset+1 == len(data) {
						return incomplete(start)
					}
					if data[offset+1] == '\\' {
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
			if offset == len(data) {
				return incomplete(start)
			}
			if 0x30 <= data[offset] && data[offset] <= 0x7e {
				offset++
			}
		}
	}

	return origLen, nil
}

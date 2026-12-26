// Package command provides tac, which reverses the order of its input lines.
package command

import (
	"bytes"
	"slices"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// newline is the default separator.
const newline = "\n"

// Tac outputs the lines of its input, the last one first.
//
//   - T1: With TacSep, the input is one text that is cut into records at that
//     separator. The records are output, the last one first, each as its own
//     item without its separator.
//   - T2: The separator ends a record, so nothing follows the last separator.
//     The newline at the end of the input is not part of the last record.
//   - T3: An empty TacSep has the effect of a newline.
//   - T4: An empty input has no output.
func Tac(options ...Option) gloo.Command[[]byte, []byte] {
	s := gloo.Configure(Settings{}, options...)
	return patterns.Accumulate(func(lines [][]byte) ([][]byte, error) {
		records := cut(lines, []byte(s.separator))
		slices.Reverse(records)
		return records, nil
	})
}

// cut returns the records of lines, in their order.
func cut(lines [][]byte, separator []byte) [][]byte {
	if len(separator) == 0 || len(lines) == 0 {
		return lines
	}
	text := append(bytes.Join(lines, []byte(newline)), newline...)
	if !bytes.HasSuffix(text, separator) {
		text = bytes.TrimSuffix(text, []byte(newline))
	}
	return bytes.Split(bytes.TrimSuffix(text, separator), separator)
}

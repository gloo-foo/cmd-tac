package command_test

import (
	"testing"

	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/run"

	command "github.com/gloo-foo/cmd-tac"
)

func TestTac(t *testing.T) {
	for _, tt := range []struct {
		name    string
		input   run.Input
		want    string
		options []command.Option
	}{
		{name: "the lines", input: "a\nb\nc\n", want: "c\nb\na\n"},
		{name: "blank lines", input: "\na\n\n", want: "\na\n\n"},
		{name: "one line", input: "a\n", want: "a\n"},
		{name: "T1 records", options: []command.Option{command.TacSep(":")}, input: "a:b:c\n", want: "c\nb\na\n"},
		{name: "T1 a long separator", options: []command.Option{command.TacSep("--")}, input: "a--b-c\n", want: "b-c\na\n"},
		{name: "T1 a record of two lines", options: []command.Option{command.TacSep(":")}, input: "a:b\nc\n", want: "b\nc\na\n"},
		{name: "T1 no separator in the input", options: []command.Option{command.TacSep(":")}, input: "a\n", want: "a\n"},
		{name: "T2 a last separator", options: []command.Option{command.TacSep(":")}, input: "a:b:\n", want: "b\na\n"},
		{name: "T2 an empty record", options: []command.Option{command.TacSep(":")}, input: "a::\n", want: "\na\n"},
		{name: "T2 a newline as separator", options: []command.Option{command.TacSep("\n")}, input: "a\n\n", want: "\na\n"},
		{name: "T2 blank lines as separator", options: []command.Option{command.TacSep("\n\n")}, input: "a\nb\n\nc\n\n", want: "c\na\nb\n"},
		{name: "T3 an empty separator", options: []command.Option{command.TacSep(":"), command.TacSep("")}, input: "a:\nb\n", want: "b\na:\n"},
		{name: "T4 no lines", input: ""},
		{name: "T4 no records", options: []command.Option{command.TacSep(":")}, input: ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testable.Test(command.Tac(tt.options...), tt.input)
			if err != nil || got != tt.want {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

// Package alias provides unprefixed names for the tac command and its flags.
//
//	import tac "github.com/gloo-foo/cmd-tac/alias"
//	tac.Tac(tac.Sep(":"))
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-tac"
)

// Option is one setting of [Tac].
type Option = command.Option

// Tac re-exports the constructor: it reverses the order of input lines.
func Tac(options ...Option) gloo.Command[[]byte, []byte] { return command.Tac(options...) }

// Sep re-exports the custom-record-separator option (-s): input is split on the
// given separator, the records are reversed, and each is emitted as its own line.
type Sep = command.TacSep

package command

import gloo "github.com/gloo-foo/framework"

// Option is one setting of [Tac]. The option is [TacSep].
type Option = gloo.Option[Settings]

// TacSep is the text that ends each record (-s). Default: a newline.
type TacSep string

// Settings is what the options of one [Tac] call select.
type Settings struct{ separator TacSep }

// Configure sets the text that ends each record.
func (v TacSep) Configure(Settings) Settings { return Settings{separator: v} }

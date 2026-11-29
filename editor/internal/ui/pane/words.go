package pane

// Words are words made from a value, made again only when it changes, so a bar drawn every frame
// allocates nothing.
type Words[Value comparable] struct {
	value Value
	made  bool
	text  string
}

// Of is the words for a value, written by write only when the value changed; write should hold
// nothing but the value, so passing it costs nothing.
func (words *Words[Value]) Of(value Value, write func(Value) string) string {
	if !words.made || value != words.value {
		words.value, words.made, words.text = value, true, write(value)
	}
	return words.text
}

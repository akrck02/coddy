package pane

// Kept is a value made from a key, made again only when the key changes, so what a frame shows
// costs nothing while what it is made from stays the same.
type Kept[Key comparable, Value any] struct {
	key   Key
	made  bool
	value Value
}

// Of is the value for a key, made by make only when the key changed; make should hold nothing
// but what the key cannot, so passing it costs nothing.
func (kept *Kept[Key, Value]) Of(key Key, make func(Key) Value) Value {
	if !kept.made || key != kept.key {
		kept.key, kept.made, kept.value = key, true, make(key)
	}
	return kept.value
}

// Words are words made from a value, made again only when it changes, so a bar drawn every frame
// allocates nothing.
type Words[Value comparable] = Kept[Value, string]

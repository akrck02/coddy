// Package kept keeps values made from data, made again only when the data changes, so a frame
// that shows them costs nothing while what they are made from stays the same.
package kept

// Value is a value made from a key, made again only when the key changes, so what a frame shows
// costs nothing while what it is made from stays the same.
type Value[Key comparable, Made any] struct {
	key   Key
	made  bool
	value Made
}

// Of is the value for a key, made by make only when the key changed; make should hold nothing
// but what the key cannot, so passing it costs nothing.
func (kept *Value[Key, Made]) Of(key Key, make func(Key) Made) Made {
	if !kept.made || key != kept.key {
		kept.key, kept.made, kept.value = key, true, make(key)
	}
	return kept.value
}

// Words are words made from a key, made again only when it changes, so a bar drawn every frame
// allocates nothing.
type Words[Key comparable] = Value[Key, string]

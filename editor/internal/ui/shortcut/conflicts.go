package shortcut

// Conflict is what a key runs already, in a place the command of an id works in too: its
// description, "" when it runs nothing there.
func (table *Table) Conflict(id string, press Press) string {
	changed, found := table.Command(id)
	if !found {
		return ""
	}
	for _, each := range table.commands {
		if each.ID == id || !shareKeyboard(changed, each) {
			continue
		}
		for _, other := range each.Keys {
			if Text(other) == Text(press) {
				return each.Description
			}
		}
	}
	return ""
}

// shareKeyboard tells whether two commands can answer the same keys at once: one works anywhere,
// or both in the same place, and neither is kept to a mode the other is not.
func shareKeyboard(first, second Command) bool {
	samePlace := first.Place == second.Place || first.Place == Anywhere || second.Place == Anywhere
	return samePlace && (first.Owner == "" || second.Owner == "" || first.Owner == second.Owner)
}

// SetKey writes, in a profile's keys, a chord as a command's key at slot; another command loses
// the chord where both work. A chord that could be typed by mistake is refused.
func (table *Table) SetKey(keys map[string][]string, id string, slot int, press Press) error {
	if !Safe(press) {
		return NotAChord
	}
	changed, found := table.Command(id)
	if !found || slot < 0 || slot >= len(changed.Keys) {
		return NotAChord
	}
	for _, each := range table.commands {
		if each.ID == id || !shareKeyboard(changed, each) {
			continue
		}
		for other, chord := range each.Keys {
			if Text(chord) == Text(press) {
				keys[each.ID] = writtenKeys(keys[each.ID], each.Keys)
				keys[each.ID][other] = ""
			}
		}
	}
	keys[id] = writtenKeys(keys[id], changed.Keys)
	keys[id][slot] = Text(press)
	return nil
}

// writtenKeys are a command's keys as a profile writes them: the profile's own, else the current.
func writtenKeys(written []string, keys []Press) []string {
	if len(written) > 0 {
		return written
	}
	texts := make([]string, len(keys))
	for index, press := range keys {
		texts[index] = Text(press)
	}
	return texts
}

// Package controls are the pieces of Coddy's screens that only a code reader needs: action
// buttons, key caps, path crumbs, tab chips, row backgrounds, and a file's icon and status colour.
// What any program would use is Go UI's. A piece lives here once two panes draw it; one pane's
// own stays in that pane.
//
// Every control keeps to one contract, so a screen reads the same whoever wrote it:
//
//   - It is a function given the context first, then what it shows, then its state.
//   - It gives back only what the person did: true on the frame a button is clicked.
//   - Its sizes are named constants in pixels, and its colours come from the theme.
//   - A control with something to name says it, for its tooltip, screen readers and tests.
package controls

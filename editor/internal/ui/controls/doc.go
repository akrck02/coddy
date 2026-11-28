// Package controls are the pieces of Coddy's screens that only a code reader needs: the buttons
// of an action, a key drawn as caps, a crumb of a path, the background of a list's row, the icon
// of a file. What any program would use (a toolbar's button, icon tabs, a text shortened to fit)
// is Go UI's, and Coddy uses it from there.
//
// Every control keeps to one contract, so a screen reads the same whoever wrote it:
//
//   - It is a function that draws in the frame being built, given the context first, then what
//     it shows, then its state (on, chosen), in that order.
//   - It gives back what the person did, and only that: true on the frame a button is clicked, an
//     action run. A control that only shows gives back nothing.
//   - Its sizes are named constants in pixels, beside it, and its colours come from the theme,
//     so a theme changes every control at once.
//   - A control with something to name says it: its tooltip and what a screen reader reads, and
//     what the window's tests find it by.
package controls

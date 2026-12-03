# Design

What every screen of Coddy keeps to. Read it before drawing a new one, or changing one.

## ⚠️ Mind the overflows

Text that runs past its box cannot be read, and it makes a screen look broken at once. A
window can be narrow, a name long, a translation longer: **every text has to fit the room it
is given, at any width.**

Before calling a screen done, choose for each text what it does when it is too long:

| The text                              | What it does                                   | Example in Coddy                         |
|---------------------------------------|------------------------------------------------|------------------------------------------|
| A name, a title, a path               | Ends in an ellipsis (`…`) at its box's edge    | An icon theme's name on its card         |
| A short description, in a grid        | Takes two lines at most, the second with `…`   | A plugin's description on its card       |
| An explanation someone has to read    | Wraps onto as many lines as it needs           | A setting's description in its sheet     |
| A button's word                       | Is short enough never to need either           | "Done", "Restart", "Open folder"         |

Go UI draws a text on one line and does not wrap it, so a long one has to be split on purpose:
a box with `Wrap: true` holding its words, or the line cut with `context.Elide`, which ends it in
`…` at a width and keeps what it cut, so asking every frame costs nothing. Split the words when
the text changes, not every frame.

## 🧱 Controls

A screen is made of Go UI's controls (`context.ToolButton`, `context.IconTabs`, …) and Coddy's own
in `internal/ui/controls`, which only a code reader needs. Both keep one contract, written at the
top of the package: the context first, then what it shows, then its state; it gives back what
the person did; its sizes are named constants and its colours the theme's. A button that does
what a key does draws its action (`controls.ActionButton`), so its tip names the key.

Then check it: a test with a text far longer than its box (see
`TestASettingsLongDescriptionWrapsInsideItsSheet` and `TestANameTooLongForItsCardEndsInAnEllipsis`),
and a capture of the screen at its narrowest, in light and dark.

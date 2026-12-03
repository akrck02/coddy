# Adding a mode

This guide is for someone who wants a new way of going through the projects, beside reading files,
reviewing changes and following uses. A mode is one package and one word in `main`.

## The idea

A mode is a lens on the same workspace. It decides which files the sidebar lists, what each row
shows beside its name, and how a changed file opens. It does not own the projects, the viewer or
the keys: the window keeps those and lends them. That is why a mode never imports `window`, and
the window imports no mode (`TestTheWindowImportsNoMode`). Each side knows only the small
contracts in `editor/internal/ui/mode`.

## The shortest way

Make a package beside the others, say `editor/internal/ui/mode/todos`, with a type that answers
`mode.Mode`. This one compiles as it is, and lists every file under its own name:

```go
// Package todos is a mode that lists every file, like the files mode, under another name.
package todos

import (
	"github.com/akrck02/coddy/editor/internal/ui/mode"
	"github.com/akrck02/coddy/editor/internal/ui/pane"
	"github.com/akrck02/coddy/editor/internal/ui/sidebar"
)

// Mode is the TODOs mode.
type Mode struct {
	window mode.Window
	models pane.Models
}

// New makes the mode; the window starts it.
func New() *Mode { return &Mode{} }

func (todos *Mode) Name() string        { return "TODOs" }
func (todos *Mode) Icon() string        { return "list-todo" }
func (todos *Mode) Description() string { return "TODOs (4): every file, to find what is left to do" }
func (todos *Mode) ChangesOnly() bool   { return false }
func (todos *Mode) ShowsChanges() bool  { return false }

func (todos *Mode) Start(window mode.Window, models pane.Models) {
	todos.window, todos.models = window, models
}

// Decorate adds nothing to a row yet.
func (todos *Mode) Decorate(row sidebar.Row) sidebar.Decoration { return sidebar.Decoration{} }
```

Then register it in `editor/cmd/coddy/main.go`, in the list of the other modes:

```go
others := append([]mode.Mode{review.New(review.DefaultReviewedPath()), uses.New(jvmBuilds), todos.New()},
	pluginmode.Modes(settings.Plugins)...)
```

Start Coddy: the rail on the far left has a fourth icon, and `⌘4` turns the mode on. The modes
plugins give come after it.

What each method answers:

- `Name` is the sidebar's title, `Icon` one of Lucide's names, `Description` the rail's tooltip.
- `ChangesOnly` lists only the files the development changed; `ShowsChanges` opens a changed
  file on its diff instead of whole.
- `Decorate(row)` is what a row shows on its right: words, a bar of progress, a dot.
- `Start` hands over the `mode.Window` and the `pane.Models`, once, before the first frame. The
  models read the workspace, run slow work, and reach the look, the keys and the toast; the
  window opens files (`Reveal`, `RevealLine`) and says which one a key acts on (`Target`).

`editor/internal/ui/mode/files/files.go` is the smallest real mode to read next.

## The powers

A mode adds only the powers it has. Each is a small interface of `mode` or `sidebar`, and the
window or the sidebar checks for it once, when the mode is turned on:

| Power | What it gives |
|---|---|
| `mode.WithBindings` | its actions and their keys (`shortcut.Binding`s), kept to while it is on; its buttons draw them with `Window.OwnBinding`. These are read once, when the window makes its keymap |
| `mode.WithFileButton` | a button in the viewer's header; pressing it presses the file's mark |
| `sidebar.Presser` | a mark on each file row to press, such as Viewed |
| `sidebar.DeletedHider` | leaves out the files the development deleted |
| `sidebar.Headed` | words beside the sidebar's title |
| `mode.WithProgress` | a count of its work in the status bar |
| `mode.WithPage` | a page shown while no file is open |
| `mode.Cover` | a view drawn over the viewer |
| `mode.UsesHolder` | the uses of a name, as ⌥F7 finds them |

Why interfaces this small? A method that only fills a contract and does nothing is a sign the
power is not the mode's. Leaving it out keeps the mode honest, and the window does without.

## Checking it

A mode's actions run only while it is on, before the window's, so a mode may give a window's key a
meaning of its own. Write their keys as a profile does: `shortcut.Chord("Alt+R")`.
`TestNoTwoCommandsShareAKeyInOnePlace` fails if a new key clashes with one already taken,
`TestEveryKeyDeclaredNamesAKey` if a chord is mistyped, and `TestTheHelpListsEveryCommand`
checks the help shows it.

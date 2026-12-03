# How it is made

This page is for someone who wants to understand how Coddy works inside before changing it. By
the end you will know how its packages lean on each other, how a frame is drawn, which work runs
off the frame, and what is kept between frames and why.

## 🧩 The idea: small contracts

Coddy is built from simple, coherent contracts, so an implementation can be written without
worrying about the rest, and the editor can grow through plugins, later versions and forks. A
generic package holds only its contract and what is true for every implementation: `builds`
knows no build system, `versioncontrol` no version control, `tree` no language. What one tool
knows (Gradle's `build` folder, git's commands) lives in its implementation. Contracts take data
and give a value back, ask only what every implementation can give, and leave a power only some
have to an interface of its own, which the caller checks for and does without.
A contract also asks nothing the caller could read itself: a pane is given the workspace, the work
queue and the look when it is made (`pane.Models`), so its `Window` asks the window only for what
the window alone knows.

## 🧱 The packages, in layers

Think of the code as a building: each floor rests on the ones below and never on those above.
A package only imports packages of its own floor or lower, so you can read the code from the
bottom up and never meet a name you have not seen yet.

```
cmd/coddy                                               the program: flags, preferences, wiring
ui/mode/files · review · uses · pluginmode              the modes
ui/window                                               the shell: layout, focus, keys, overlays
ui/titlebar · notes · moderail                          what the window draws around the panes: the bar, the cards, the rail
ui/navigation/usesearch                                 the uses of a name, across the projects
ui/navigation · mode                                    going to a name; what a mode is, and what it may do
ui/viewer/title · settings · pluginmenu                 the file's name and buttons, the settings screen, the plugins' menu
ui/viewer · sidebar · finder · servers · settings/plugincards   the panes, and the settings' plugins section
ui/pane · dialogs · chosenfolder · declarations · settings/keymap   what a pane is made with, the sheets, a folder's hint, what files declare, the keys section
ui/controls · statusbar · viewer/formatted              Coddy's own controls, the status bar, Markdown laid out
ui/shortcut · theme                                     the keys' contract, the colours and the icons
ui/shortcut/keyprofile · theme/icontheme                a person's profiles of keys, Zed's icon themes
ui/frame · kept · linewrap · navigation/trail · sidebar/wordfilter   one frame's input, kept values, wrapped lines, the way back, paths by words
────────────────────────────────────────────────────────the interface above, the domain below
languageserver/fleet · plugins                          what the window runs: the servers, the plugins
workspace · language/jvm · project/serverfiles          what is open; Java and Kotlin; what servers wrote
project/document · languageserver/datafolder · plugins/manifest   a file opened, a server's data folder, a plugin.json
project · project/diff · languageserver · versioncontrol/git · format/highlight · language/jvm/gradle · jvm/maven · plugins/keyring   the domain
action · configuration · project/builds · project/tree · text · versioncontrol · language · format/english · format/markdown · install · work · watch · machine   the base: nothing of Coddy below them
```

The floors are not chosen by taste: the imports decide them. A package sits higher than every
package it imports, so the base imports nothing of Coddy, the domain only what is below it, and
each floor of the interface only what is drawn beneath it. The window sits high because it holds
every pane. The modes sit over it, though neither imports the other: `main` hands the modes to the
window, which knows them only as `mode.Mode`. When a change makes a package climb, it has started
to lean on something above it, and that is worth a second look.

All of them live in `editor/internal/`, but for the program in `editor/cmd/coddy`. The
repository holds two more Go modules beside the editor. `sdk/` is what a plugin is written with:
the `sdk` package is the protocol plugins speak, and `sdk/jsonrpc` the connection both sides of it
read and write through. Coddy talks to language servers and to plugins with the same
`jsonrpc.Conn`, and a plugin answers with it too, so one connection is written and tested once.
Each method of the protocol is an `sdk.Request`, its name typed with what it is asked and what it
answers, as vscode-jsonrpc's `RequestType` types the Language Server Protocol's. Coddy asks every one
but `initialize` with one function, `plugins.Ask`; `initialize` is sent as the program starts. The sdk answers each through `sdk.On`, which decodes its
params for a handler of those very types, so the compiler keeps both sides to the same messages.
Serving starts by making a table of these answers by method, once. The official plugins are
the third module, `plugins/`, built on the sdk alone. The editor and the
plugins both depend on the sdk and never on each other, and Go keeps them from reaching into the
editor's `editor/internal/`. The [contributing guide](8-contributing.md)
says in one line what each one holds; `editor/cmd/coddy/rules_test.go` checks the floors that
matter most: no pane, and nothing outside `editor/internal/ui/` imports anything inside it, and no pane imports `window`;
the window imports no mode; the domain imports nothing of the interface; the language table
imports nothing at all.

Why so many floors? Because each one can be tested alone. `workspace` reads projects without a
window. `fleet` runs language servers for a workspace of no projects: like a pane, it is handed
what it reads when it is made (`fleet.Models`: the workspace, what is in sight, the toast). A pane draws for a test window that
answers a handful of questions.

## 🖼️ How a frame is built

Go UI is *immediate mode*: it asks the program to describe the whole window again at every
frame, as a sheet of paper redrawn from scratch rather than a board whose pieces are moved. The
program's `Window.Build` (`editor/internal/ui/window/build.go`) is that description. It runs in this order:

1. **Take what came back.** `work.Take` applies the results of the background jobs that finished
   since the last frame (a repository read, a server's answer).
2. **Handle the keys.** One action runs (see below), the open file takes what was typed, and
   the folded sidebar comes back if the keyboard went to it. Whether a command acts is worked out from where the keyboard is in
   this frame (`keyboardPlace`): its pane, whether it types in a file, the dialog open.
3. **Tell the servers.** `fleet.Serve` gets the file open and tells its server only if the text
   changed since it was told; `usesearch.Uses.Advance` moves a search of uses a step on.
4. **Describe the panes.** The mode rail, the sidebar, the title bar and the viewer (or the
   hint of a folder chosen in the sidebar, or a mode's own page), then the status bar.
5. **Draw the overlays.** The dialogs over the window are one list, `overlays`, made once by
   `overlaysOf` (`editor/internal/ui/window/build.go`): the finder, the base dialog, the plugins'
   dialog, the servers' panel, the questions about unsaved edits. Each says whether it is open and how it is drawn; the list
   draws the open ones and tells whether any is, so a new dialog is one line, and the panes stop
   taking keys while it is up. The sheets
   themselves are in `editor/internal/ui/dialogs`: each shows what it is given and tells what was
   chosen, and the window does what that means.
6. **Notes and toasts** go last, on top of everything.

The window holds the panes and answers what they ask, and little else. A job whose fields
nothing else reads is a small type of its own beside it: `edits` (`window/edits.go`) keeps the
file's edits safe, saving them, asking before they are lost and asking when the file changed on
disk; `fold` remembers whether the sidebar is folded away and brings it back when the keyboard
goes to it; `projects` opens, reads and closes the projects and keeps what is in sight of
them, with `listing`, the files the finder can open and the changed files in the sidebar's
order; `baseChoice` asks what to compare against and compares the projects again.

A mode may have powers beyond every mode's, such as a button in the file's header, a progress
for the status bar, a page of its own, or a view that covers the file. Whether the mode on has
them only changes with the mode, so `turnOn` asks once, as the mode is turned on, and keeps the
answers in `modePowers`. A power the mode lacks is nil, and the frame does without it. The rule
is the one below, in what is kept between frames: what changes with data is worked out when the
data changes.

The table of commands is built by functions that take the window the commands act on
(`editingCommands`, `viewCommands`…), because a table is data, not something the window does.

The sidebar, the code and the finder's results are not boxes of Go UI but lists the program
paints itself (`Context.Paint`), drawing only the rows in sight. That is how a long file scrolls as
fast as a short one.

## 👁️ The viewer and the sidebar decide first, then paint

The viewer and the sidebar paint every frame, but what they paint rarely changes. So each one
works out what it shows when something changes, and its painting only reads the result. A
painter who measures the wall once and then paints it is faster than one who measures at every
stroke.

**The viewer** shows one file in three ways: whole, as its changes, or as the uses of a name.
Each way is a `presentation` (`editor/internal/ui/viewer/presentation.go`), a value with no
fields, so choosing one costs nothing. When the mode, the file, its uses or a fold change,
`layOut` asks the presentation to work out what it shows. The view's `layout` keeps the rows of a
diff or of the uses, with their folds, the uses in screen columns and the marks along the scroll
bar. The view's own fields keep the rest: the runs that F7 steps to (`Hunks`, of changes or of
uses), the gutter's marks of the lines that changed (`Marks`) and the words changed inside a line
(`Inline`). A new way to show a file is one more presentation, and the loop that paints the rows
does not change. What is edited lives apart, in `Editing`: the buffer, and its colours made
again once typing pauses (`colourPause`, 300 ms), so typing a word does not colour the file at
every letter. The file's name and its buttons are
drawn above it by `viewer/title`, which reads the view and switches how it shows.

**The sidebar** lists what a mode asks for. A mode hands it a `sidebar.Listing`: a name,
whether only changes are listed, and what each row adds (`Decorate`). A mode that can do more
says so with an interface of its own: `Headed` for words beside the title, `Presser` for a mark
to press, `DeletedHider` to leave deleted files out, `Chooser` for files of its own, such as a
search's. The sidebar checks for them once, when the listing is set, as the version controls'
powers are checked (see below). Its `lister` turns the projects and the listing into rows only
when what they show changes: a folder opened, a filter typed, a project entered, the projects
read again. The rows' decorations are made then too, so a frame only paints the rows in sight.

## 🧩 A program made of actions

Saving a file, opening a folder, going to the next change: these are things Coddy can do, whether
or not a key, a button or a menu asks for them. So they are written once, as an `action.Action`
(`editor/internal/action`), which knows nothing of the interface:

```go
action.Action{ID: "next-change", Icon: "diff", Description: "Next change in the file",
    Do: func() { viewer.List.StepTo(viewer.Hunks, 1) }}
```

An action has a name that stays (its `ID`), what a person reads of it, when it can act (`Applies`)
and what it does (`Do`). The window is the one `action.Catalog`: it finds every action by name in
its table of commands, where each is kept once. Everything that asks for an action is a way in to
that catalog and nothing more: the keys, the buttons and the menu today, and a command line, a tool
for a language model (MCP) or a remote window tomorrow. Each asks by the name, so all of them do
the same thing, and a test proves it (`TestAnActionAskedForByItsNameDoesWhatItsKeyDoes`).
`action.Run` asks a catalog by name: a name nobody has gives `action.unknown`, and an action asked
for while it cannot act gives `action.cannot-act-now`.

Where an action is offered is the interface's business. A mode has its own (`mode.WithBindings`),
the finder, the settings and the editor theirs, the window the rest, and the menu and the screens
show some of them as buttons. That is a list of places, not a part of the action.

Not yet: the actions are still declared by the window and the panes, whose state their `Do` reads.
When the first way in without a window comes (a command line, MCP), the actions of the domain
(saving, opening a folder, reading the projects again) move to the packages they are about, and
an action takes its arguments by name, so a command line or a tool can give them.

### ⌨️ Keys are a way in

A key could be read anywhere: the finder could check for `↓`, the editor for `Backspace`. Coddy
did that once, and it went wrong in quiet ways. The help did not list those keys, a profile could
not change them, and nobody noticed when two places wanted the same key.

So no pane reads a key. A key is bound to an action, as a `shortcut.Binding`
(`editor/internal/ui/shortcut/binding.go`): the action, and the keys that ask for it.

```go
shortcut.Binding{Keys: []shortcut.Press{shortcut.Chord("F7")}, Action: nextChange}
```

The keys are written as a profile writes them (`"Command+Shift+F"`), so Coddy's own keys read
like a person's. A press is a key with **exactly** its modifiers: `F7` is not `⇧F7`, and no rule
of order decides between them. The help writes each key from the press itself (`shortcut.Label`),
so what it shows cannot drift from what runs.

The window gathers every binding into one table, a `shortcut.Table`, once, and again when a profile
changes. A `shortcut.Keymap` holds the table with the profiles of keys, so it is never stale: the
window runs its commands, and the settings' keys section, made with it, changes their keys without
asking the window. Each command says where it works (a `shortcut.Place` the window names) and which mode it is
kept to, so the table alone finds a key's conflicts and what a new key takes from. The order
is the order of precedence, from the inside out: the mode's own keys, then the finder's, the
settings' and the editor's, then the window's. `Table.Pressed` gives the first command whose key was
pressed and that the window says can act now: `Tab` indents while editing, and moves between
the panes elsewhere. It asks whether a command can act only once its key is pressed, so a frame
with no key pressed asks no command anything. One rule covers typing. While a file is edited, a key that types a character
(`Press.Types`) types it, even if a profile gave it to an action.

The panes, modes and dialogs that have keys each answer one method: `Bindings()` for the finder,
the settings and a mode (`mode.WithBindings`), `CaretBindings` and `EditingBindings` for the
editor. Two tests keep the table honest. `TestNoTwoCommandsShareAKeyInOnePlace` fails when two
actions want one key in one place, and `TestEveryKeyDeclaredNamesAKey` fails when a chord is
mistyped.

### 🖱️ Buttons and menus are ways in too

A button and a menu item that do what a key does are the same action with the same keys: the
pane asks for its binding by the action's name, `models.Keyboard.Binding("next-change")` (a mode
asks the window for its own with `OwnBinding`), and draws it with `controls.ActionButton` or
`controls.ActionItem`. The button's tip is the action's description and its key, "Next change in
the file (F7)", written from the keys of the profile chosen; a click does what the key does.
Before, each button wrote its key by hand, and four of them had it wrong (`b` for `⌘⇧B`, `r` for
`⌘R`, `v` for `⌘⇧V`, `⇧1` for `⌥1`). A button may change how it looks for the state it shows,
its icon or its words, since a binding is a value: what it does and its key stay the action's.

## 🧵 The threads

Only one goroutine touches the interface: the one that builds frames. Anything slow (reading a
repository, asking a server, searching) runs elsewhere, through a `work.Queue`
(`editor/internal/work/work.go`):

- `Run(key, job)` starts the job on its own goroutine. The job returns a small function, and that
  function runs on the interface's goroutine at the next `Take`. So a job never changes the
  window's state while a frame reads it.
- A key names a job. A newer job with the same key cancels the older one through its
  `context.Context`, and the older result is thrown away. Asking for a definition twice in a row
  runs under the key `"definition"`, so only the second answer is ever shown.
- `Post(apply)` hands a function to the interface's goroutine from any other one, such as a
  watcher's: it runs at the next `Take`, like a job's result.
- `Read` lets at most six repositories be read at once, so a big workspace on a slow disk does
  not start dozens of git processes together.
- When a result comes back the queue calls `wake`, which asks the window for a frame. The window
  draws only when something happens, so without this the result would wait for the next key.
  A language server's client calls `wake` too, the moment what it says of itself changes; while
  one is at work, the servers' views ask for a frame as each second starts, so its clock moves.
  The client keeps what a server says, and the workspace folders it reads, in a report of its
  own, which lets go of its lock before it calls `wake`: whoever is woken may ask what changed
  straight away. The documents it told the server have a lock of their own, so sending a file
  never waits for a progress note.

In tests and captures the queue is *synchronous*: every job runs at once, and the one frame shows
its result.

### 👂 Hearing the disk

A project is read again when its folders change on disk, so a file saved by another editor, a
checkout or a commit shows without `⌘R`. The `watch` package hears the folders (inotify on Linux,
else polling) and tells one `Batch` per quiet burst: the folders changed and the time of the last
change. A goroutine posts each batch to the window, and `whatChanged`, a pure function, says which
projects to read again (`window/watching.go`):

- **Folders belong to the projects that asked for them.** A project watches each folder holding a
  file it lists and every folder above it up to its root (Java's `src/main/java/com/` holds only
  folders, yet a package made there must be heard), the folders git neither tracks nor ignores
  with those inside them (`FolderLister`, so a folder just made is heard even empty), and its
  version control's state folders. Git lists the untracked folders with `ls-files --others
  --exclude-standard --directory`, which gives only the top of each, then its ignored folders
  inside those (`--ignored`), which the walk down them skips: a `.gitignore` inside an untracked
  folder counts too. A folder git ignores, as a build's `out/` or a `node_modules`, is never
  walked nor watched, so a build writing there reads nothing. The state folders come from
  `rev-parse --git-dir --git-common-dir`: a worktree's own folder (`HEAD`, `index`) and the common one, with its refs.
  A commit in a worktree moves a ref in the common folder, so every checkout of it reads again.
- **A reading that began after the batch's last change has seen it**, so the batch is dropped:
  saving reads its project, and the save's own change, heard a moment later, is older than that
  reading. A change heard while a reading that began before it runs waits for it to arrive.
- **The state as Coddy's own reading left it is no change.** `git diff` rewrites the index once
  after a file is touched with its text unchanged. Each reading stamps its state folders
  (`StateStamp`: their files' names, times and sizes, leaving locks and messages out) right after
  its last git call that may write; a batch that names only state folders whose stamp is still
  that one reads nothing. A state written after that call is another program's: the stamp is
  left empty, so its change is read. Only a `git add` landing while Coddy's own `git diff` runs
  is taken for Coddy's, and shows with the next change.

Nothing of this runs in a frame: the stamps are read in a job, and the folders are handed to the
watcher by a goroutine of its own, as asking inotify for thousands of folders takes milliseconds.

## 🌿 Git, and other version controls

Everything Coddy knows of a development comes from its version control, read off the frame.
`editor/internal/versioncontrol` holds the words every version control speaks (a `Change`, its
`Status`, a `Comparison`, a `FileDiff`, a `Hit` of a search) and the little contract a project is
read through: six questions (the branch, the default base, the files, the changes, a file at a
revision, a file's diff). Git answers them in `versioncontrol/git`, which runs the `git` command;
a plugin can answer them for another version control, over the sdk's `versionControl/…` messages.
`workspace` is given the version controls and their markers (`.git`, `.hg`) and reads each folder
opened through the first whose marker it holds. A folder none of them reads is a plain folder,
read by `project.FolderControl`: every file on disk, no change. When such a folder holds
repositories and loose files too, it is a project of its own that leaves the repositories' folders
out (`LeftOut`); each repository keeps the folder's path in `Project.Root`, and the sidebar draws
the repository's rows where its folder would be. A list of changes only has no use for places, so
there the repositories are listed flat, as always.

Git is a plugin too, a built-in one (`plugins.BuiltIn`), so a person can turn it off like any
other; turned off, it is left out of the version controls `workspace` is given. It stays compiled
in: no program between, the same speed. Only `plugins` imports it, and a test keeps it so.

Why so few questions? A contract asks only what every version control can give. Git gives more:
the commits ahead (`History`), the lines each file adds and removes (`Counter`), a content id that
marks a reviewed file (`Fingerprinter`), a fast search (`Searcher`), a pull request fetched without
checking it out (`Fetcher`), the folders it neither tracks nor ignores (`FolderLister`) and
those where it keeps its state (`StateStamper`, both below). Each is an interface of its own, and the code that wants one checks
for it and does without: a plugin's project has no counts, and a plain folder's search reads its
files one by one (`versioncontrol.Search`), skipping binary files and those over a megabyte.

## ☕ Languages beyond their table

What Coddy knows of most languages is a line of `language`'s table. Java and Kotlin need more,
and all of it lives in `editor/internal/language/jvm`: the tree as IntelliJ lays it out, what each
class file declares (its badge), kotlin-lsp's model, and the source of a class a server points into
a jar. Each build tool is a package of its own beside it, so what a tool knows lives with the tool:
`jvm/gradle` reads Gradle's builds and gives servers the help they need with Gradle (a Gradle home
of their own, its daemons stopped, a fingerprint of the build files), and `jvm/maven` reads Maven's.
No package imports `jvm`, `gradle` or `maven` but `main` (and `jvm` its two tools): each part of Coddy declares
the little it needs (`tree.Layout`, `builds.Reader`, `languageserver.Home`, `datafolder.Builds`, `datafolder.ModelParts`, `navigation.Libraries`, `usesearch.Mentions`,
`tree.Declarations`), and `main` gives it `jvm`'s, `gradle`'s and `maven`'s. Another language with
such needs is a package beside `jvm` and a few lines in `main`.

The language server client knows none of this help's timing. It runs a server where a
`languageserver.Launch` says: in a root or for folders, with a data folder, an index folder,
folders given in place of projects, and a home of its own for its build tool. `languageserver/datafolder` keeps what lives in that data
folder: the indexes, how long the last reading took, and the projects' kept models. The fleet
reads that folder before a server starts and fills the launch. Once the server's import settles,
it keeps the models and stops the build tool's daemons.

## 🗄️ What is kept between frames, and why

A frame that does nothing new should cost almost nothing. The rule is: **work that only changes
with data is done when the data changes, not each time it is drawn.**
`editor/internal/ui/window/idle_test.go` holds the line: an idle frame may make at most 31 allocations in
the files mode, 49 in the review mode and 43 in the uses mode, whatever the size of the file and the
workspace. Nearly all of those are Go UI's own and the test window's screen reader. Coddy's own are
the paintings it hands Go UI, one closure each.

What is kept, and what makes it stale:

| What | Where | Made again when |
|---|---|---|
| Labels, counts, the branch, line numbers, the file's crumbs, the mode's progress | `kept.Value` | the value they are made from changes |
| Rows, their decorations and badges, the header | `sidebar.Rebuild` | the projects, the filter or the mode change (`Rebuilds` counts it) |
| The trees per filter typed | `sidebar` (`treeCache`) | kept for the last 4 filters, so Backspace is instant |
| The command table (`shortcut.Table`) | `shortcut.Keymap` | a profile is chosen, made, removed, or one of its keys changes |
| Markdown laid out | `viewer`, with `viewer/formatted` | the text's `document.TextVersion` changes |
| The documents read | `workspace.Documents` | the file's time or size on disk changed, checked when it is opened |
| What each file declares (the tree's letters) | `declarations.Reader`, by the project as read | the project is read again: the new reading is a new project, whose files are read afresh |
| The open file's place on disk | `viewer.Viewer.Path` | another file is opened |
| Where each use of a name is drawn, in screen columns | `viewer` (`columnsOfUses`) | the uses or the file change |
| The start of the mode's own action IDs, for `OwnBinding` | `window` (`ownPrefix`) | another mode is turned on |
| What the mode on can do beyond every mode | `window` (`modePowers`) | another mode is turned on |
| Each file's server, and its key, which holds its root | `fleet` | the projects change |
| What each server was told | `fleet` | the open file's `document.TextVersion` changed |
| The servers' views (status bar, panel) | `fleet.Fleet.Views` | a server says something new (`languageserver.Client.ProgressVersion`), one starts, stops, rests or is measured, the projects change; each second while one is at work |

Two of these deserve a word more.

**The documents** are kept up to a budget a person chooses in *Settings › Memory* (a slider from 32
to 512 MB in steps of 32; `DefaultDocumentMegabytes`, 64, until then, in `editor/internal/workspace/cache.go`), and the
least recently opened go first, at once when the budget shrinks. A file of code takes about 100
to 350 KB once read: its two versions, its diff and its colours weigh far more than its text. Their size is an estimate
from their text and lines, not a measure. Each remembers its file's time and size, so a file
changed by another program is read again when it is opened, never in a frame.

**The language servers** come from the plugins on whose program speaks lsp: `languageserver.Server` says
how to run one, and the plugin's `plugin.json` fills it in (`manifest.Manifest.Server`, in `plugins/manifest`). A plugin
is always a program Coddy talks to; a language server is simply one whose protocol Coddy knows
already, so its plugin needs to say only how to run it. Coddy keeps no table of its own; Go, Java,
Kotlin and Python are its official plugins, in `plugins/`, read at start.

**A place in a file** (`viewer.Place`) counts characters in the line as it is on disk, where a tab
is one character: that is how language servers and searches count, so a place asked about, a use
found and a declaration gone to all mean the same character. Only drawing turns a tab into the
spaces up to its stop (`highlight.Column`), and the line the viewer gives (`LineText`) keeps its tabs.

**A language server** is told the file open and nothing else. When another file is opened, the
old one is closed on the server (`didClose`), so a server never holds every file a person
browsed.

## 📦 Where the libraries come from

The window is drawn by [Go UI](https://github.com/akrck02/go-ui) on
[Go Renderer](https://github.com/akrck02/go-renderer), and the code is coloured by
[Chroma](https://github.com/alecthomas/chroma). Bubble's `goui` module points at its neighbours
through local paths, so `go.mod` replaces Bubble's and Go UI's `v0.0.0` with real versions.

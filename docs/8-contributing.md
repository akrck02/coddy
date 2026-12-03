# Contributing

This page is for someone who wants to change Coddy. By the end you will know where each
piece lives, how to build and test it, and how to add a mode.

## The one rule

Coddy writes a file of a repository only when someone saves it, and git only reads.

- `document.Save` is the one function that writes inside a repository: the whole file at once,
  through a file beside it renamed over it, and never over a change made on disk since it was read
  (`document.changed-on-disk`). `TestOnlyTheSaveWritesInARepository` fails on a file write
  anywhere else; the marks of the files viewed and the record of what language servers wrote,
  both kept in the reader's own folder, are the only other places allowed.
- Language servers are other programs and may write in a repository (`jdtls` does). What they
  write is never the person's change: `serverfiles.Record.SortOut` takes it out of the review, and
  the sidebar lists it. A server never edits a file the person reads: the client answers every
  `workspace/applyEdit` with "not applied".
- Every git command goes through `editor/internal/versioncontrol/git`, which runs only the commands on its read-only
  list and refuses the rest (`git.command-not-read-only`): no commit, no push, no checkout.
- What Coddy does is an `action.Action`, in the window's catalog by name; keys, buttons and the
  menu only ask for it. No pane reads a key: every key is a `shortcut.Binding` of an action, so the
  help lists it and a profile can change it, and a button draws the same binding
  (`controls.ActionButton`), so its tip names the key the profile gave it. While a file is edited, a key that types a character types it
  (`TestNoCommandTakesAKeyThatTypesWhileEditing`).

## Where things are

Packages are named by what they are about, and grouped by area: a folder inside another says
"this is part of that". Everything that draws or reads the keyboard is under `internal/ui/`;
everything else is the domain, which works without a window.

```
sdk/                           a module of its own: what a plugin is written with
  sdk                          the protocol plugins speak
  screen/                      a plugin's mode drawn with Go UI
  jsonrpc/                     the connection to another program: language servers and plugins
plugins/                       a module of its own: the official plugins, built on the sdk alone
editor/                        a module of its own: Coddy, built on the sdk
  cmd/coddy/                   the program: flags, the modes it registers, the window
  internal/
    ui/                        the interface: a folder, not a package
      window/                  the window: layout, commands, overlays, unsaved edits, the sidebar's fold
      servers/                 the language servers' button, its list and their panel
      statusbar/               the bar at the bottom: changed files, projects, progress, branch
      viewer/                  a file's view: whole, as its changes, or as the uses of a name
        formatted/             a Markdown file laid out as the viewer shows it formatted
        title/                 the file's name above it: its folders as crumbs, how it changed, a check after a save, and the buttons that choose how it shows
      sidebar/                 the projects' tree, its filter and the rows' decorations
        wordfilter/            the paths that hold each word typed, in any order and case
      finder/                  finding files by name, lines by content, and the uses of a name
      settings/                the settings screen: its sections, the appearance and the memory
        keymap/                the keys section: every action's keys, the profiles, a key recorded
        plugincards/           the plugins section: a card per plugin, its settings, what it needs, installs
      navigation/              going to a name: its declaration and back, its card, asking its server
        usesearch/             finding the uses of a name across the projects, each place checked by its server
        trail/                 the places followed, to go back to and forward again
      mode/                    what a mode is, and what it asks of the window
        files/                 the files mode: read any file
        review/                the review mode: the changes, each marked as viewed
        uses/                  the uses mode: every use of a name across the projects in sight
        pluginmode/            a mode a plugin gives, its screen drawn by the plugin
      shortcut/                the keys' contract: bindings, chords, the command table and its keymap
        keyprofile/            a person's profiles of keys, kept as files, one chosen at a time
      pane/                    what a pane is made with and scrolls with: its models, the toast, a scrolling list, a bar's size
      frame/                   what the person did in one frame: the keys, the clicks, the wheel
      kept/                    a value made from data and kept until the data changes, such as a label's words
      controls/                Coddy's own controls two panes or more draw: action buttons, key caps, crumbs, tab chips, rows, file icons
      linewrap/                long lines broken to a width, and prose wrapped to its box
      dialogs/                 the sheets over the window: the base, a list to choose from, a question
      pluginmenu/              what plugins add to the menu: their actions, and pull requests to review
      chosenfolder/            a folder chosen in the sidebar, shown in the file's place as a hint
      titlebar/                the bar over the file: what is in front, the search, the mode's settings, the menu
      notes/                   the cards where the pointer rests: a hover, why a project is left out
      moderail/                the strip on the far left that chooses the mode
      declarations/            what files declare under their own names, read once in the background
      theme/                   colour themes in Zed's format, the look, Lucide's icons and the pictures drawn
        icontheme/             Zed's icon themes: which picture each file and folder is drawn with
    action/                    what Coddy can do, by name: an action, when it can, what it does; the catalog
    configuration/             Coddy's own folder, where it keeps what it remembers between runs
    project/                   one project as Coddy reads it: its branch, base, changes and files
      document/                a file opened: its two sides, coloured, its diff, and saving it
      diff/                    a diff as shown: its rows and folds, its hunks, the gutter's marks
      tree/                    the tree of a project's folders, and the Layout a language gives it
      builds/                  what a project's builds publish and depend on, and a build Reader
      serverfiles/             the files language servers wrote, told apart from the person's changes
    workspace/                 what is open: folders, projects, their bases, the documents read
    text/                      a file being edited: lines, caret, selection, undo
    format/                    a folder, no package: the formats text is shown in
      english/                 a count of things and a first capital, in English
      highlight/               Chroma's tokens, cut into lines of coloured pieces
      markdown/                a Markdown file read into blocks, for the viewer to lay out
    languageserver/            one language server: how to run it and what to ask it, over jsonrpc
      fleet/                   the language servers a window runs: start, tell, rest, install, measure
      datafolder/              a server's data folder: its indexes, its last reading time, kept models
    plugins/                   the plugins installed: their state, their programs, their settings' values
      manifest/                what a plugin.json declares: its program, contributions, settings, requirements
      keyring/                 the secrets plugins keep, in the system's keyring
    install/                   finding the programs Coddy runs, and installing a missing one
    machine/                   what the computer has to give: room on a disk, a folder's size, a process's memory
    work/                      background jobs, and what they give back to the frame
    watch/                     which folders changed on disk: inotify on Linux, else polling, one quiet burst at a time
    versioncontrol/            what Coddy asks of a version control, its powers, and a search without one
      git/                     the built-in one: the read-only git commands
    language/                  what Coddy knows of each language: names, extensions, server, icon, fences
      jvm/                     Java and Kotlin: IntelliJ's tree, classes, imports, kotlin-lsp's model, jars
        gradle/                Gradle: its builds, a project's fingerprint, what cannot import, a server's own home
        maven/                 Maven: what a pom.xml publishes and depends on
```

How these lean on each other, floor by floor, is in [how it is made](4-how-it-is-made.md).
`editor/cmd/coddy/rules_test.go` keeps the arrows pointing down:

| Test | It checks |
|---|---|
| `TestNothingOutsideTheInterfaceImportsIt` | no package outside `ui/` imports one inside it, nor Go UI |
| `TestNoPaneImportsTheWindow` | no pane, nor `navigation` and their parts, imports `window` |
| `TestTheWindowImportsNoMode` | `window` imports none of `files`, `review`, `uses` and `pluginmode` |
| `TestOnlyThePluginsKnowGit` | no package but `plugins` imports `versioncontrol/git` |
| `TestOnlyMainKnowsJava` | no package imports `language/jvm`, `jvm/gradle` or `jvm/maven` but `jvm` itself: `main` hands them out |
| `TestTheThemeKnowsNeitherTheControlsNorVersionControl` | `theme` imports neither `controls` nor `versioncontrol` |
| `TestTheBaseConceptsImportNothingOfTheReader` | `language`, `machine` and `watch` are base concepts, and import nothing of Coddy |
| `TestJavaKnowsNothingOfTheLanguageServers` | neither `jvm` nor its `gradle` and `maven` import `languageserver` |

Tests check what the program does, and the arrows that keep it apart. How the code is written
(the length of a function or a file, how imports are grouped, a reason beside each `_ =`, the
language names kept in their table) is a rule of review, not a test: a test of style is code
that has nothing to do with the program, and every change pays for it.

## How a pane talks to the window

A pane never imports `window`. What the window only holds, it hands over when the pane is made:
`pane.Models` points at the workspace, the work queue, the appearance, the frame's keys, the
toast, the keyboard, the file open and the projects in sight, as Zed hands each view its model.

- `pane.Keyboard` says which pane has the keyboard (a pane moves it there itself, and Tab
  toggles it), whether a dialog covers the window, whether editing is off, and the binding of
  each action by its name.
- `pane.Opened` says which file the viewer shows and whether it has edits not saved, so the
  sidebar marks it without asking.
- `pane.Projects` says which projects are hidden, which files are in the project entered, which
  projects the searches look in, and the changed files in order; it lists them again when a
  mode's marks change. The window's `projects` type answers it, and also opens, reads and
  closes the projects.

Every pane takes the models when it is made (the finder, the sidebar, the viewer, the title bar, the
settings, the plugins' menu, the servers' panel, the navigator and the search of uses), and a
mode in `Start`. The finder is also given the files it finds by name, and the title bar the
viewer, whose buttons it draws, and the items plugins add to its menu. A pane reads them itself, so the
window passes no call through to them.

What only the window knows (how to open a file and reveal it, what the keys act on) each pane
asks through an interface of its own named `Window`, such as `OpenFile(file)`, and `window.Window`
implements all of them. Each answer lives beside the window's job it belongs to (`OpenFile` in
`opening.go`, `ShowUses` in `modes.go`); `panes.go` holds those that belong to no other. A new
need is either a field read from the models, or a new method on the pane's interface and its
answer in the window's file for that job.

A part only some readers have, such as going to a definition (`viewer.Navigator`) or reading
what files declare (`sidebar.DeclarationReader`), is an interface of its own, handed to the pane
in a field; nil means there is none, and the pane does without it. A power the window itself
may lack, such as listing the files servers wrote (`sidebar.ServerFiles`), the pane checks for
on its `Window`. Either way a test's window only has to answer what every window answers.
`panes.go` checks at build time that the reader's window has every such power. A power
that a mode has, such as the review's button in the file's header (`viewer.Marker`), is the
mode itself, handed to the pane that draws it.

## Adding a language, a server, a theme, a mode or a plugin

Each has its guide: [a language](5-guides/1-adding-a-language.md),
[a language server](5-guides/2-adding-a-language-server.md),
[a theme](5-guides/3-adding-a-theme.md), [a mode](5-guides/4-adding-a-mode.md) and
[a plugin](5-guides/5-writing-a-plugin.md).

## Drawing a screen

[`editor/DESIGN.md`](../editor/DESIGN.md) says what every screen keeps to. Above all: no text runs past its box.

## Errors

Each package declares its errors in `errors.go` with Go Renderer's `failure` package, such as
`failure.Define("review.marks-not-kept", "the files marked as viewed could not be kept on disk")`, and tests each
one in `errors_test.go`. `errors.New` and `fmt.Errorf` are not used; `TestNoErrorIsMadeWithoutACode`
looks for them.

## Building and testing

```bash
go build -C editor -o ../out/coddy ./cmd/coddy
gofmt -l .                                    # every module at once
for module in editor sdk plugins; do (cd $module && go vet ./... && go test ./...); done
```

`gofmt -l` prints nothing when every file is formatted. The window's tests drive the real window
headless, with uitest, on small repositories they make in a temporary folder. `-capture out.png`
draws one frame to a picture, which is the quickest way to look at a change.

A frame is drawn some sixty times a second, so what it costs matters more than most code. The
benchmarks in `editor/internal/ui/window/frames_test.go` draw whole frames of the real window,
idle and scrolling, in each of the reader's own modes, and say what one costs in time and
allocations. Run them before and after a change that touches the frame:

```bash
go test ./editor/internal/ui/window -run '^$' -bench Frame -benchmem
```

## Proposing a change

A small fix goes straight to a branch. A bigger change starts as a proposal in `docs/proposals/`,
numbered, with why, what (requirements with their checks), what is out of scope, the design and
the tasks. The author approves the proposal and then its plan before the code is written. If the
plan turns out wrong while building, the proposal changes first, and says what changed.

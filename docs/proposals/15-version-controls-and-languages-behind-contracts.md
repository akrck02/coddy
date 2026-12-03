# 15. Version controls and languages behind contracts

> Status: done · Author's approval: proposal ☑ plan ☑

## Why

Git and Java are spread through the editor's core. Half the core imports `git`, most of it only
for its types (`git.Status`, `git.Change`, `git.Hit`), and the content search runs `git grep`, so
a plain folder opened since proposal 12 finds no text at all. Java's knowledge sits in five places
that should know no language: `lsp` prepares Gradle for jdtls and kotlin-lsp, `servers` counts
Gradle daemons, `navigation` opens `.jar` files, `sidebar` and `window` read the kinds of class.
Every new version control or language would add more of the same. This change puts each behind a
small contract, with git and the JVM as its first implementations, so the next one is a folder
and a line in `main`.

## What

| Id | Requirement | Check |
|---|---|---|
| R1 | What every version control speaks (`Status`, `Change`, `Comparison`, `FileDiff`, `LineCounts`) and the contract `VersionControl` are the package `versioncontrol` | `go build`; the core imports `versioncontrol`, not `git` |
| R2 | Git is `versioncontrol/git`, registered in `main` with its marker `.git`, as a plugin's version control is; only `main` imports it | a test: no package but `cmd/coddy` imports `versioncontrol/git` |
| R3 | What only git can do (count lines, fingerprint a file's text, merge base, commits ahead, fetch a pull request, search with `git grep`) are powers a version control may have; the core checks for each and does without | the tests of the review, the counts and the pull requests pass unchanged |
| R4 | The content search finds text in a project whose version control cannot search, a plain folder above all | test `TestTheContentSearchFindsTextInAPlainFolder` |
| R5 | What Coddy needs of a language beyond the table (its tree, its builds, what its server needs, a dependency's source, the kinds of its files) is the contract `language.Support` | `go build` |
| R6 | Java and Kotlin are `language/jvm`: the IntelliJ tree, the kinds of class, Gradle and Maven, the Gradle home and daemons of the servers, the kept models, the sources in `.jar` files; only `main` imports it | a test: no package but `cmd/coddy` imports `language/jvm`; `java`, `gradle` and Java's half of `builds` are gone |
| R7 | Nothing changes for the person using Coddy | every test passes, with only imports and names changed but for R3 and R4; a capture before and after is the same to the byte |
| R8 | The docs show the two contracts and how to add a version control or a language | `4-how-it-is-made.md`, `8-contributing.md`, the guides *Adding a language* and *Adding a language server* |

## Out of scope

- Moving `language/jvm` into the `java` and `kotlin` plugins: the sdk would have to carry
  `language.Support` first. This change is what makes that move possible later.
- Support for another language (`language/golang`): it comes when someone needs it.
- New features of version controls: plugins keep the six questions they answer today.

## Design

**Version control.** `versioncontrol` holds the vocabulary moved out of `git`, and the contract
moved out of `codebase` (`Branch`, `DefaultBase`, `Files`, `Changes`, `ReadAt`, `Diff`). The powers
only git has are interfaces of their own beside it, as the panes' powers are (`Counter`,
`Fingerprinter`, `Searcher`, `Fetcher`…); `codebase` asks for each with a type check and does
without when it is missing, as it already does for a plugin's version control. `workspace` stops
asking `git.IsRepository`: `main` gives it git as one more marked version control, `{Marker: ".git",
Control: git.Control}`, first in the list, and turning git off removes it from the list.

**The search without git.** When a project's version control is no `Searcher`, the content search
reads the project's files itself, off the frame, with the limits it has today (lines per file,
hits in all). It skips files too large to show and files that are not text.

**Languages.** `language` keeps its table and adds `Support`, an interface whose every method
may answer "nothing here": the tree a project is laid out in (`codebase.Layout`), the builds it
reads (`builds.Build`), what a server needs before it starts and once it has imported (the Gradle
home, the models kept, the daemons stopped), why a project cannot be imported, the source of a
place a server points into a packed dependency, and the kind of a file for its badge. `main`
registers the supports; each caller asks the one for the language at hand. `builds` keeps only
the vocabulary (`Build`, `Links`); its Gradle and Maven readers move into `language/jvm`.

*The exact methods are settled while building T1 and T4, from what each caller asks today; if
they differ from this sketch, the proposal changes first.*

**Not taken:** one contract for both version controls and languages, as "project kinds": they
change for different reasons (a repository can be Java and Mercurial). And moving the JVM straight
into its plugins: the sdk would need the whole contract before anything else worked.

## Tasks

- [x] T1 — `versioncontrol`: the vocabulary and the contract; `git` implements it · R1
- [x] T2 — git under `versioncontrol/git`, registered in `main` with its marker, its powers as
  interfaces · R2, R3 · the arrow test
- [x] T3 — the content search without git · R4 · `TestTheContentSearchFindsTextInAPlainFolder`
- [x] T4 — `language.Support` and its registry; `language/jvm` with the tree, the kinds of class
  and the builds · R5, R6
- [x] T5 — the servers' Gradle (home, models, daemons, imports that fail) behind `Support` · R6
- [x] T6 — the sources in `.jar` files behind `Support` · R6 · the arrow test
- [x] T7 — docs, the capture before and after · R7, R8

## Changed while building

The author ended the proposals while this one was being built ("prototype phase"), so these
changes were made without stopping:

- **Git is registered by `plugins`, not `main`.** Git is the built-in plugin, so `plugins` gives
  `plugins.Git` and its marker, and the window puts it first among the version controls unless it
  is turned off. The arrow test is `TestOnlyThePluginsKnowGit`, on direct imports.
- **No one `language.Support`.** `language` imports nothing of Coddy (its table is data), so it
  cannot name `codebase.Layout` or `builds.Build`. Each part declares the contract it needs instead,
  as the panes do: `codebase.Layout`, `builds.Reader`, `lsp.Gradle`, `navigation.PackedSources`
  and a function reading a `language.ClassKind` (the kinds of class, data, moved into `language`).
  `main` fills them with `jvm`'s, through `window.Settings` and `uses.New`.
- **`jvm` imports no `lsp`**, so lsp's tests can use the real Gradle help: the protocol's half of
  the jar lookup (`lsp.ClassInJar`, the location) stays in `navigation.FromJar`, and kotlin-lsp's
  model words (`ModelFile`, `ModelTool`, `ExportCommand`) are lsp's.
- **`builds.Read` takes its readers**; `builds.Readers` and `IsBuildFile` are gone.
- A project with no version control is not read: `codebase.no-version-control`.

## Result

Built: R1 to R8. `versioncontrol` and `versioncontrol/git`; one `LoadProject` that asks for
`History`, `Counter` and `Fingerprinter`; the review of a pull request asks for `Fetcher`; the
content search uses `Searcher` or reads the files (`TestTheContentSearchFindsTextInAPlainFolder`,
and a capture of a plain folder shows its lines found). `language/jvm` holds what `java`, `gradle`,
Java's half of `builds` and the jar lookup held; `TestOnlyMainKnowsJava` and
`TestJavaKnowsNothingOfTheLanguageServers` keep it apart. Every test passes; captures of the same
file before and after are the same to the byte, in dark and light, for this repository's README
and for a small Java project (IntelliJ's tree, the badges, git's status). The tests with the real
servers pass too, jdtls 1.63 (on Java 25) and kotlin-lsp 271.2085: the second start of kotlin-lsp
reads its project from the model kept, with no Gradle daemon, through `jvm.Gradle`.

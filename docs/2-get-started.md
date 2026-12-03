# Get started

You need Go 1.25 or later and a C compiler, as the window is opened through cgo. On macOS that is
the Xcode command line tools (`xcode-select --install`), and the window is drawn with Metal. On
Linux it is drawn with OpenGL, whose headers Go Renderer lists in its
[getting started](https://github.com/akrck02/go-renderer/blob/main/docs/2-get-started.md)
(Fedora: `sudo dnf install mesa-libGL-devel libXcursor-devel libXrandr-devel libXinerama-devel
libXi-devel libXxf86vm-devel wayland-devel libxkbcommon-devel`).

```bash
go build -C editor -o ../out/coddy ./cmd/coddy
./out/coddy /path/to/workspace                 # a folder of repositories
./out/coddy ../api ../web                      # or the repositories themselves
./out/coddy -base origin/release/2.4 /path/to/workspace
```

| Flag | |
|---|---|
| `-base ref` | Compare every project against this branch, tag or commit |
| `-committed` | Compare the last commit only, leaving out changes not committed yet |
| `-open project/path` | Open a file at the start |
| `-review` | Start in the review mode |
| `-find text` | Start with the finder searching the files' content for a text |
| `-code-font file.ttf` | Read the code in this TrueType face (default the system's: SF Mono on a Mac, the desktop's monospaced font on Linux; Go Mono where there is none) |
| `-all` | Show every project, even if only the changes were shown last time |
| `-read-only` | Start read-only: files are only read, not edited |
| `-light` | Start in One Light (the theme is chosen in the settings otherwise, and remembered) |
| `-server-data folder` | Keep the language servers' indexes in this folder, another disk say (remembered) |
| `-server-memory 2g` | The most memory each Java language server may take (default 2g) |
| `-keep-indexes 1` | How many of kotlin-lsp's indexes to keep, one per set of projects, about 5 GB each (default 1) |
| `-width`, `-height`, `-capture shot.png` | go-ui's window flags; `-capture` draws one frame to a picture |

```bash
(cd editor && go vet ./... && go test ./...)   # the interface tests drive the window with no display
```

## Bring your icons 🎨

The file icons can come from any icon theme made for Zed, such as
[Catppuccin's](https://github.com/catppuccin/zed-icons). If Zed is installed, its icon themes are
listed already. Otherwise, copy the extension's folder (the one holding `icon_themes/`) into the
reader's `icon-themes/` folder, beside `themes/`: on a Mac
`~/Library/Application Support/coddy/icon-themes/`, on Linux
`~/.config/coddy/icon-themes/`. Start the reader, open the settings (`⌘,`) and choose one
under *File icons*; it is remembered.

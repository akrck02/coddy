<p align="center"><img alt="" src="docs/images/logo.svg" width="120"></p>

<div align="center">

# Coddy

**A small, fast code reader for developments that change many repositories at once.**
Open a folder of projects, see which ones a development changed against their base branch, and
read each changed file's diff without leaving the keyboard. Fix what you find as you read, follow
names across repositories with their language servers, or lock it and only read.

[![Test](https://github.com/akrck02/coddy/actions/workflows/test.yaml/badge.svg)](https://github.com/akrck02/coddy/actions/workflows/test.yaml)
[![Go](https://img.shields.io/github/go-mod/go-version/akrck02/coddy)](editor/go.mod)
![Platforms](https://img.shields.io/badge/runs%20on-macOS%20%7C%20Linux-informational)
![Status](https://img.shields.io/badge/status-experiment-orange)
[![Licence](https://img.shields.io/github/license/akrck02/coddy)](LICENSE)

</div>

> ⚠️ **Status: an experiment, not suitable for production use.** It only reads git, but it edits
> files when you ask it to.

<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/hero-dark.png">
  <img alt="Coddy reviewing a development across two repositories: the changed files by project on the left, each with its lines added and removed, and a Go file's diff on the right, with the words that changed inside a line marked" src="docs/images/hero-light.png" width="720">
</picture>
</p>

## 🚀 Quick start

```bash
go build -C editor -o ../out/coddy ./cmd/coddy
./out/coddy ~/workspace                    # a folder of repositories
./out/coddy -review -base origin/release/2.4 ~/workspace
```

It needs Go 1.25 or later and a C compiler: the window is opened through cgo, drawn with Metal on
macOS and OpenGL on Linux. The language servers come with the official plugins
(`plugins/install.sh`). `F1` shows every key. [More on getting started →](docs/2-get-started.md)

The repository holds three Go modules released together: `editor/` is Coddy, `sdk/` is what a
plugin is written with, and `plugins/` are the official plugins, built on the sdk alone.

## 📚 Documentation

| | |
|---|---|
| [What it does](docs/1-features.md) | The goals, what it looks like, how it works, the modes, editing, language servers. |
| [Get started](docs/2-get-started.md) | Building, running and every flag. |
| [Keys](docs/3-keys.md) | Every key, in each mode and while editing. |
| [How it is made](docs/4-how-it-is-made.md) | The packages in floors, actions and keys, how a frame is built, the threads. |
| [Guides](docs/5-guides/) | Adding a language, a language server, a theme, a mode or a plugin. |
| [Contributing](docs/8-contributing.md) | The one rule, where things are, building and testing, proposing a change. |
| [Proposals](docs/proposals) | Each change as it was proposed, approved and tried. |

## 🤖 AI disclosure

All of Coddy so far was written by an AI assistant (Claude, by Anthropic) under my direction, since
November 2026; commits made with it carry a `Co-Authored-By: Claude` line. **Pending thorough review.**

## Licence

MIT, see [LICENSE](LICENSE).

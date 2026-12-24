# Orb

[![License: GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue.svg)](LICENSE)
[![Go 1.22+](https://img.shields.io/badge/go-1.22%2B-00ADD8.svg)](https://go.dev)
[![Latest release](https://img.shields.io/github/v/release/Hamuz-git/Orb)](https://github.com/Hamuz-git/Orb/releases/latest)

**One command for all your package managers.** Say what you want to do, and Orb
picks the right manager and runs the right command, with the syntax you already
know.

> **v1.0** — Arch Linux (`pacman`, `paru`, `yay`), Flatpak and Homebrew on
> Linux are tested end to end. Every other backend is written from the official
> documentation of its manager and is **experimental**: please open an issue
> with what does not work.

## Why Orb is open source

Orb was built with AI assistance, and I like open-source software: I use it
every day and I want the tools I build to give back the same freedom. I also
believe that code generated with AI should be open source: it is derived from
the work of all the people who wrote the code and the documentation that
trained the model, and hiding it would turn that shared knowledge into a
private asset. Keeping it open means anyone can read it, audit it, learn from
it, fork it and improve it — and it keeps the project honest about what the AI
wrote and what I changed.

That is why Orb is released under the **GNU GPL v3**, and why the full source and
the exact release configuration live in this repository.

## Install

| Method | Command | Best for |
|---|---|---|
| Quick install script | `curl … \| sh` / `irm … \| iex` | Linux, macOS, FreeBSD, NetBSD, Windows |
| Direct download (archives) | [release page](https://github.com/Hamuz-git/Orb/releases/latest) | manual install, any system |
| Native packages (deb/rpm/apk/pacman) | from the release page | standalone `.deb`, `.rpm`, … |
| Homebrew tap | `brew install Hamuz-git/tap/orb` | macOS and Linux |
| Scoop bucket | `scoop install orb` | Windows |
| COPR (Fedora) | `sudo dnf copr enable hamuz/orb` | Fedora, signed metadata |
| OBS (openSUSE) | `sudo zypper addrepo <repo URL> hamuz-orb` | openSUSE, signed metadata |
| PPA (Ubuntu) | `sudo add-apt-repository ppa:hamuz/orb` | Ubuntu 24.04+ |
| Go install | `go install github.com/Hamuz-git/Orb/cmd/orb@latest` | Go 1.22+ |
| Docker (GHCR) | `docker run --rm ghcr.io/hamuz-git/orb` | containers, CI, demos |
| From source | `go build -o orb ./cmd/orb` | Go 1.22+ |

### Quick install

**Linux, macOS, FreeBSD, NetBSD** — downloads the right binary and installs it
in `~/.local/bin` (no `sudo` needed):

```sh
curl -fsSL https://raw.githubusercontent.com/Hamuz-git/Orb/main/scripts/install.sh | sh
```

**Windows** — downloads the right zip and installs it in
`%LOCALAPPDATA%\Orb\bin`, adding that folder to your user `PATH`:

```powershell
irm https://raw.githubusercontent.com/Hamuz-git/Orb/main/scripts/install.ps1 | iex
```

Both scripts pick the archive for your operating system and CPU and never touch
system folders. If `~/.local/bin` is not in your `PATH`, the script prints a
warning with the line to add to your shell configuration.

### Direct download (archives)

Every release ships one archive per platform (`.tar.gz` for Unix-like systems,
`.zip` for Windows) plus native Linux packages. Grab them from the
[release page](https://github.com/Hamuz-git/Orb/releases/latest):

- Linux, macOS, FreeBSD, NetBSD: `orb_<os>_<arch>.tar.gz`
- Windows: `orb_windows_<arch>.zip`

`amd64` is x86-64, `arm64` is ARM64.

Then install it by hand:

```sh
tar -xzf orb_linux_amd64.tar.gz
mkdir -p ~/.local/bin
install -m 755 orb ~/.local/bin/orb
```

On macOS, if the archive came from a browser or AirDrop, remove the quarantine
flag once:

```sh
xattr -d com.apple.quarantine ~/.local/bin/orb
```

On Windows, extract the zip and move `orb.exe` to
`%LOCALAPPDATA%\Orb\bin`, then add that folder to your `PATH`.

### Native packages (deb, rpm, apk, pacman)

Every release also ships native packages, built from the same binaries as the
archives. They install `orb` in `/usr/bin` and the license and the README in
`/usr/share/doc/orb`:

| System | Package | Install |
|---|---|---|
| Debian, Ubuntu, Mint | `orb_amd64.deb`, `orb_arm64.deb` | `sudo apt install ./orb_amd64.deb` |
| Fedora, RHEL | `orb_amd64.rpm`, `orb_arm64.rpm` | `sudo dnf install ./orb_amd64.rpm` |
| openSUSE | `orb_amd64.rpm`, `orb_arm64.rpm` | use the signed [OBS repository](#obs-opensuse) |
| Alpine | `orb_amd64.apk`, `orb_arm64.apk` | `sudo apk add --allow-untrusted ./orb_amd64.apk` |
| Arch Linux | `orb_amd64.pkg.tar.zst`, `orb_arm64.pkg.tar.zst` | `sudo pacman -U orb_amd64.pkg.tar.zst` |

Download them from the
[latest release](https://github.com/Hamuz-git/Orb/releases/latest), or directly
with `releases/latest/download/<file>`.

The release packages are **not signed with a PGP key**, so Fedora 41 and newer
and openSUSE refuse them by default. Use a repository instead: COPR for Fedora
and OBS for openSUSE both serve signed metadata and a working install. If you
prefer the standalone RPM, use `sudo rpm -i --nosignature --nodeps orb_amd64.rpm`
on Fedora or `sudo zypper install --allow-unsigned-rpm ./orb_amd64.rpm` on
openSUSE.

On Debian and Ubuntu the package recommends `glow`, which `apt` installs if it
is available in your repositories.

### Homebrew

```sh
brew install Hamuz-git/tap/orb
```

The formula is published in
[Hamuz-git/homebrew-tap](https://github.com/Hamuz-git/homebrew-tap) and mirrored
in [packaging/homebrew/orb.rb](packaging/homebrew/orb.rb). It installs the
release binary for macOS or Linux and recommends `glow` for the full-screen
help.

### Scoop (Windows)

```powershell
scoop bucket add hamuz https://github.com/Hamuz-git/scoop-bucket
scoop install orb
```

The manifest lives in
[Hamuz-git/scoop-bucket](https://github.com/Hamuz-git/scoop-bucket) and installs
the `orb.exe` from the release, so `scoop update orb` follows new versions.

### winget

The winget manifest is in review in
[microsoft/winget-pkgs](https://github.com/microsoft/winget-pkgs/pull/504101).

### COPR (Fedora)

Fedora has a live
[COPR repository](https://copr.fedorainfracloud.org/coprs/hamuz/orb/), so the
install above works with `dnf`:

```sh
sudo dnf copr enable hamuz/orb
sudo dnf install orb
```

### OBS (openSUSE)

The [OBS repository](https://build.opensuse.org/project/show/home:Hamuz:orb)
publishes signed packages for Tumbleweed and Leap 16.0 on x86_64 and aarch64.
Pick the repository for your release and architecture:

```sh
# Tumbleweed x86_64
sudo zypper addrepo -f \
  https://download.opensuse.org/repositories/home:/Hamuz:/orb/openSUSE_Tumbleweed/ \
  hamuz-orb

# Tumbleweed aarch64
sudo zypper addrepo -f \
  https://download.opensuse.org/repositories/home:/Hamuz:/orb/openSUSE_Tumbleweed_ARM/ \
  hamuz-orb

# Leap 16.0 (x86_64 or aarch64)
sudo zypper addrepo -f \
  https://download.opensuse.org/repositories/home:/Hamuz:/orb/openSUSE_Leap_16.0/ \
  hamuz-orb

sudo zypper refresh
sudo zypper install orb
```

`zypper` imports the OBS signing key when you confirm the repository.

### PPA (Ubuntu)

The Ubuntu PPA is live at
[`ppa:hamuz/orb`](https://launchpad.net/~hamuz/+archive/ubuntu/orb) for Ubuntu
24.04 (Noble) and 26.04 (Resolute):

```sh
sudo add-apt-repository ppa:hamuz/orb
sudo apt update
sudo apt install orb
orb help
```

### Not yet published

- **AUR** (`orb-bin`): `PKGBUILD` and `.SRCINFO` ready in `packaging/aur/`,
  blocked by globally paused AUR registrations.
- **Chocolatey**: `orb.nuspec` ready in `packaging/choco/`, needs a Windows
  machine and an API key.
- **Void, Alpine, Gentoo, FreeBSD, NetBSD, MacPorts**: source packages are
  prepared in `packaging/` and waiting to be submitted to each distribution
  (see [packaging/README.md](packaging/README.md)).

### Go install

With **Go 1.22 or newer** the latest release can be installed straight from the
module proxy:

```sh
go install github.com/Hamuz-git/Orb/cmd/orb@latest
```

The binary is written to `$GOBIN` (or `$(go env GOPATH)/bin`). API documentation
lives on [pkg.go.dev](https://pkg.go.dev/github.com/Hamuz-git/Orb).

### pkgit

[pkgit](https://git.symlinx.net/pkgit) builds and installs Orb directly from
git with `pkgit -i https://github.com/Hamuz-git/Orb.git`; **Go and Git must be
installed** (`./cmd/orb` is compiled locally and pkgit fetches the repository
with `git`). `glow` is optional: without it `orb help` prints the raw Markdown
(see [Optional: full-screen help](#optional-full-screen-help)).

pkgit 1.2.0 has several bugs with packages that use `bldit.lua` such as Orb:
`pkgit -u` reports `Orb.git is already up to date` without updating it,
`pkgit -r Orb.git` and `pkgit -f -i Orb.git` crash with a Lua error, and
`pkgit -i .` does not copy the local source into `~/.local/share/pkgit`.
Until those fixes land:

- to update or reinstall Orb, remove `~/.local/share/pkgit/Orb.git` and run
  `pkgit -i https://github.com/Hamuz-git/Orb.git` again (or `pkgit -i Orb.git`
  if the repository is already listed in `~/.config/pkgit/repos.lua`);
- to uninstall Orb, remove `~/.local/bin/orb` and
  `~/.local/share/pkgit/Orb.git` by hand;
- the `'dependencies' is not a table` and `'targets' is not a table` messages
  during install are harmless fallback noise; add `-q` to hide them.

### Docker (GHCR)

A container image with the static binary is published to the GitHub Container
Registry on every release:

```sh
docker run --rm ghcr.io/hamuz-git/orb help
```

The image is based on Alpine Linux, so `apk` is available inside it for quick
tests and demos:

```sh
docker run --rm ghcr.io/hamuz-git/orb search vim
```

### From source

You need **Go 1.22 or newer**:

```sh
git clone https://github.com/Hamuz-git/Orb.git
cd Orb
go build -o orb ./cmd/orb
mkdir -p ~/.local/bin
install -m 755 orb ~/.local/bin/orb
```

There are no C dependencies: `CGO_ENABLED=0` builds work everywhere, which is
also how the release binaries are produced.

### Optional: full-screen help

`orb help` opens in a pager (press `q` to close) when one of these is
installed: [glow](https://github.com/charmbracelet/glow),
[mdcat](https://github.com/swsnr/mdcat) or
[bat](https://github.com/sharkdp/bat). Without them it prints the raw Markdown.
The style is monochrome and follows the terminal's default colors: bold
headings with rules under them, boxed tables and a hanging indent for list
text.

```sh
brew install glow        # macOS, Linux
```

When the output is piped (`orb help | less`), Orb always prints the raw
Markdown.

## Usage

```sh
orb install vlc        # install (shows a menu if several managers have it)
orb remove vlc         # remove
orb removedeps vlc     # remove together with its dependencies
orb search vlc         # search in all the managers at once
orb info vlc           # show package details
orb list               # installed packages, one list, with the manager next to each
orb update vlc         # update one package
orb update             # refresh the package list (with a safety warning)
orb updateall          # update the whole system
orb run paru -Qi vim   # pass a command straight to a manager
orb help               # all commands and aliases
```

Every command has familiar aliases (`add`, `-S`, `uninstall`, `-Syu`,
`upgrade`...). `orb help` lists them all.

### Commands

| Command | Aliases | What it does |
|---|---|---|
| `install` | `add`, `-S`, `in`, `-i` | Install a package |
| `remove` | `uninstall`, `-R`, `rm`, `del`, `erase` | Remove a package |
| `removedeps` | `-Rs` | Remove a package together with its dependencies |
| `update` | `refresh`, `-Sy`, `ref` | With a name: update that package. Without arguments: refresh the package list |
| `updateall` | `upgrade`, `-Syu`, `dup`, `full-upgrade` | Update the whole system |
| `search` | `-Ss`, `se` | Search a package in all the managers |
| `list` | `ls`, `-Q` | List the installed packages, with the manager next to each one |
| `info` | `show`, `-Si`, `if` | Show the details of a package |
| `run` | | `orb run <manager> <arguments>`: pass a command straight to a manager |
| `help` | `-h`, `--help` | Show the help page |

### Options

| Option | What it does |
|---|---|
| `--from <manager>` | Use that manager directly, without the menu |
| `--only <a,b>` | Use only these managers |
| `--skip <a,b>` | Leave these managers out |
| `-y`, `--yes` | Skip the confirmation |

## Supported managers

| System | Managers |
|---|---|
| Linux (universal) | `flatpak`, `snap`, `brew` |
| Arch Linux | `pacman`, `paru`, `yay` |
| Debian, Ubuntu | `apt`, `mist` |
| Fedora | `dnf`, `copr` |
| macOS | `brew`, `port`, `mas` (updates only) |
| openSUSE | `zypper`, `opi` |
| Void Linux | `xbps` |
| Alpine Linux | `apk` |
| Gentoo | `emerge` |
| FreeBSD | `pkg` |
| NetBSD | `pkgin` |
| Windows | `winget`, `choco` |

An action that a manager does not have (for example `removedeps` with
`flatpak`) is reported clearly, instead of inventing something.

## How Orb works

1. It detects which managers are installed.
2. It asks all of them at the same time, with a time limit: a manager that does
   not answer is marked as "no answer" and does not block the others.
3. It shows a menu with the manager, the version and the origin. With one
   choice only, the menu is skipped. For `remove` and `update` the menu shows
   where the package is already installed.
4. It asks for confirmation, then runs the right command. It passes the option
   that avoids asking again, so you never answer yes twice.

When a helper is installed, the manager it works on top of is skipped, because
the helper already does its work: `paru` or `yay` cover `pacman`, `mist` covers
`apt`. When both `paru` and `yay` are installed, only `paru` is used.

## updateall

Updates all the detected managers, one after the other: system managers first,
then helpers, then user-level managers. One confirmation at the start, and the
`sudo` password only once. If a system manager fails, the helpers are skipped
(the system libraries they build against may be inconsistent). If a helper or
a user-level manager fails, the others go on. At the end Orb prints a summary
with the outcome of every manager.

## sudo

Orb adds `sudo` only where it is needed, and only for the commands that change
the system: before `pacman`, `apt`, `dnf`, `zypper`... and never before `paru`,
`yay`, `brew` or `flatpak`. Reading commands (`info`, `list`, `search`) never
use it.

## Scripts, cron and pipes

When nobody can press a key, Orb never opens a menu or asks a question. It uses
the only available manager, or exits with a message that lists the choices and
points to `--from` and `-y`.

## Adding a manager

See [docs/adding-a-backend.md](docs/adding-a-backend.md). A backend is a small
table of commands plus a parser for the search and info output; nothing else in
Orb needs to change.

## Building a release

This section is for maintainers publishing a new Orb version; you do not need
it to install Orb.

Releases are built with [GoReleaser](https://goreleaser.com) from
[.goreleaser.yaml](.goreleaser.yaml). The GitHub Actions workflow in
[.github/workflows/release.yml](.github/workflows/release.yml) runs on every
tag that starts with `v` and publishes the archives and the native Linux packages
(`deb`, `rpm`, `apk`, `pacman`):

```sh
git tag -a v1.0 -m "Orb v1.0"
git push origin v1.0
```

To build the same archives locally:

```sh
goreleaser release --clean --snapshot
```

Or cross-compile a single target by hand:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o orb ./cmd/orb
```

## License

Orb is free software, released under the
[GNU General Public License v3.0](LICENSE). You can use it, study it, share it
and modify it; if you distribute a modified version, it must stay under the
same license.

# Orb

One command for all your package managers.

    orb <command> [package] [options]

## Commands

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
| `help` | `-h`, `--help` | Show this page |

Every word has one single meaning in Orb, even where other managers use it differently. For example `list` only shows installed packages, never the available ones (use `search` for that).

## Options

| Option | What it does |
|---|---|
| `--from <manager>` | Use that manager directly, without the menu |
| `--only <a,b>` | Use only these managers |
| `--skip <a,b>` | Leave these managers out |
| `-y`, `--yes` | Skip the confirmation |

## Supported managers

| System | Managers |
|---|---|
| Linux (universal) | `flatpak`, `snap` |
| Linux and macOS (universal) | `brew` |
| Arch Linux | `pacman`, `paru`, `yay` |
| Debian, Ubuntu | `apt`, `mist` |
| Fedora | `dnf`, `copr` |
| macOS | `port`, `mas` (updates only) |
| openSUSE | `zypper`, `opi` |
| Void Linux | `xbps` |
| Alpine Linux | `apk` |
| Gentoo | `emerge` |
| FreeBSD | `pkg` |
| NetBSD | `pkgin` |
| Windows | `winget`, `choco` |

An action that a manager does not have is reported clearly, instead of inventing something.

## How Orb works

1. It detects which managers are installed.
2. It asks all of them at the same time, with a time limit: a manager that does not answer is marked as "no answer" and does not block the others.
3. It shows a menu with the manager, the version and the origin. With one choice only, the menu is skipped. For `remove` and `update` the menu shows where the package is already installed.
4. It asks for confirmation, then runs the right command. It passes the option that avoids asking again, so you never answer yes twice.

When a helper is installed, the manager it works on top of is skipped, because the helper already does its work: `paru` or `yay` cover `pacman`, `mist` covers `apt`. When both `paru` and `yay` are installed, only `paru` is used.

## updateall

Updates all the detected managers, one after the other: system managers first, then helpers, then user-level managers. One confirmation at the start, and the `sudo` password only once. If a system manager fails, the helpers are skipped (they build against the system libraries). If a helper or a user-level manager fails, the others go on. At the end Orb prints a summary with the outcome of every manager.

## sudo

Orb adds `sudo` only where it is needed and only for the commands that change the system: before `pacman`, `apt`, `dnf`, `zypper`... and never before `paru`, `yay`, `brew` or `flatpak`. Reading commands (`info`, `list`, `search`) never use it.

## Scripts, cron and pipes

When nobody can press a key, Orb never opens a menu or asks a question. It uses the only available manager, or exits with a message that lists the choices and points to `--from` and `-y`.

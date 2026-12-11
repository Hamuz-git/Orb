# Adding a package manager

Every manager Orb supports is one entry of the `backends` list in `cmd/orb/backends.go`.
The rest of the program (menus, confirmation, `updateall`, `search`, `list`) works on that list,
so a new manager does not need changes anywhere else, unless its output needs a new parser.

## 1. Describe the manager

A `backend` has these fields:

| Field | Meaning |
|---|---|
| `name` | The name shown to the user and used with `--from` |
| `program` | The program to look for in the `PATH`, when it differs from `name` (for example `xbps-install`) |
| `oses` | The operating systems it makes sense on (`runtime.GOOS` names). Empty means any. Use it for names that other systems might use for something else (`pkg`, `port`) |
| `kind` | `kindSystem`, `kindHelper` or `kindUser`: decides the order of use and the failure rules of `updateall` |
| `sudo` | `true` when the commands that change the system need `sudo` in front. `false` for managers that elevate by themselves (`paru`, `yay`) and for managers that must never run as root (`brew`) |
| `covers` | The managers whose work this one already does (`paru` covers `pacman` and `yay`; `mist` covers `apt`). Orb skips the covered ones |
| `actions` | The commands of each Orb action (see below) |
| `infoInstalledOnly` | `true` when `info` works only for installed packages |
| `available` | Function: is the package available to install? Returns its target name, version and origin |
| `installed` | Function: is the package installed? Same result |
| `parseList` | Function: turns the output of the `list` action into name and version pairs |

`available` and `installed` can be `nil`: then Orb assumes the package may be there, and the manager always appears in the menu.

## 2. Write the actions

`actions` maps an Orb action to a list of commands. **Every command starts with its program**, because some
managers use more than one (`xbps-install`, `xbps-remove`, `xbps-query`) and some actions need more than one
command (`apt update` and then `apt full-upgrade`).

| Action | Used by |
|---|---|
| `install`, `remove`, `removedeps` | the commands with the same name |
| `update` | `update <package>` |
| `updateall` | `updateall` |
| `refresh` | `update` without arguments (refresh the package list only) |
| `info`, `list`, `search` | the commands with the same name (read-only: they never use `sudo`) |

Rules to keep in mind:

- The package name is added at the end of the last command. If it must go somewhere else, put `"{pkg}"` in that place (`emerge --unmerge {pkg}`, then `emerge --depclean`).
- **A missing action means "not supported"**: Orb says it clearly instead of inventing something. Do not map an action to a command that does something different.
- Options that avoid a second confirmation (`--noconfirm`, `-y`...) belong in the actions that change the system. Orb asks once, then passes them.
- Read-only actions never ask for confirmation.
- Output that Orb parses is requested with `LC_ALL=C`, so it is always in English (`capture` does it).

Helpers to build them: `one("apt", "install", "-y")` is an action with one command, and
`{step("apt", "update"), step("apt", "full-upgrade", "-y")}` is an action with two.

## 3. Ask about packages

Two ready-made helpers cover most managers:

- `infoQuery`: for commands whose output has lines like `Version : 1.2`. The command failing means "not there".
- `wordsQuery`: for commands that print a line of words (`name version`).

If a manager needs something special, write a function with the signature `func(pkg string) (pkgInfo, lookupStatus)`, like `brewAvailable`.

## 4. Put it in the list

Add the entry to `backends`, **in the order of use**: system managers first, then helpers, then user-level managers.
If the manager has the same command line as `pacman` (as `paru` and `yay` do), use `pacmanFamily`.

## 5. Try it

- `orb list --from <manager>`
- `orb search <package> --from <manager>`
- `orb info <package> --from <manager>`
- `orb updateall --only <manager>`

Test install and remove with a small package you do not need.

## 6. Document it

Add the manager to the table of supported systems in `README.md` and in `cmd/orb/help.md`.

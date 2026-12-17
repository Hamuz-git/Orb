# openSUSE (zypper) via OBS

Packaging for the [Open Build Service](https://build.opensuse.org), the build
service behind the `zypper` repositories used by openSUSE Tumbleweed and Leap.

The project is **live** at
<https://build.opensuse.org/project/show/home:Hamuz:orb>. All four builds
(Tumbleweed x86_64/aarch64 and Leap 16.0 x86_64/aarch64) succeeded.

The package repackages the static Linux release binaries, exactly like the COPR
package. `_service` downloads both archives from the GitHub release; the spec
checks their SHA-256 and installs the one matching the build architecture.

## What you need

An OBS account. Create one at <https://build.opensuse.org> and choose a
username. The files and commands below assume the username `Hamuz`; replace it
everywhere if your OBS username is different.

Install `osc`:

```sh
sudo zypper install osc                          # openSUSE
sudo pacman -S python-pipx && pipx install osc   # Arch Linux
# or on any distribution: pipx install osc
```

If `osc` is not found after `pipx install`, run `pipx ensurepath` and open a
new shell.

The first `osc` command asks for the OBS username and password and stores them
in `~/.config/osc/oscrc`.

## Create the project and package

From the Orb repository:

```sh
osc meta prj home:Hamuz:orb -F packaging/obs/project.xml
osc meta pkg home:Hamuz:orb orb -F packaging/obs/package.xml
osc checkout home:Hamuz:orb orb
```

Then copy the package files into the checkout and commit:

```sh
cp packaging/obs/orb.spec packaging/obs/_service packaging/obs/orb.changes home:Hamuz:orb/orb/
cd home:Hamuz:orb/orb
osc add orb.spec _service orb.changes
osc commit -m "Orb 1.0"
```

OBS runs the `_service`, downloads the two release archives and builds the
package. The project builds four targets:

| Repository | Architecture |
|---|---|
| `openSUSE_Tumbleweed` | x86_64 |
| `openSUSE_Tumbleweed_ARM` | aarch64 |
| `openSUSE_Leap_16.0` | x86_64, aarch64 |

The package normally appears in the repositories a few minutes after the build
succeeds.

## Install

Tumbleweed on x86_64:

```sh
sudo zypper addrepo -f \
  https://download.opensuse.org/repositories/home:/Hamuz:/orb/openSUSE_Tumbleweed/ \
  hamuz-orb
sudo zypper refresh
sudo zypper install orb
```

Tumbleweed on aarch64:

```sh
sudo zypper addrepo -f \
  https://download.opensuse.org/repositories/home:/Hamuz:/orb/openSUSE_Tumbleweed_ARM/ \
  hamuz-orb
sudo zypper refresh
sudo zypper install orb
```

Leap 16.0:

```sh
sudo zypper addrepo -f \
  https://download.opensuse.org/repositories/home:/Hamuz:/orb/openSUSE_Leap_16.0/ \
  hamuz-orb
sudo zypper refresh
sudo zypper install orb
```

The OBS project page is
<https://build.opensuse.org/project/show/home:Hamuz:orb>. OBS signs the
repository metadata and the RPMs with its own key; `zypper` imports it when you
confirm the repository.

## New release

1. Update `Version` in `orb.spec`.
2. Update the two `path` values in `_service` to the new tag.
3. Update both SHA-256 values in `orb.spec` from `checksums.txt`.
4. Add an entry to `orb.changes`.
5. Commit the changes with `osc`.

# Publishing Orb

Orb is distributed from one place: the GitHub release of a tag. Every channel
below either serves those files or repackages them.

| Channel | State | Who publishes |
|---|---|---|
| `deb`, `rpm`, `apk`, `pacman` packages | **live** in every release | nothing to do (GoReleaser) |
| Homebrew tap | **live** | update the formula (see below) |
| Scoop bucket | **live** | update the manifest (see below) |
| winget | manifest ready, [PR #504101](https://github.com/microsoft/winget-pkgs/pull/504101) open | merged by the winget team |
| AUR (`orb-bin`) | files ready in `aur/` | blocked: AUR registration is globally paused |
| COPR (Fedora) | **live** at `hamuz/orb` | update `orb.spec` and upload the new SRPM |
| openSUSE (OBS) | files ready in `obs/`, project not created | you: OBS account, then `osc` |
| PPA (Ubuntu) | **live** at `ppa:hamuz/orb` | `sudo add-apt-repository ppa:hamuz/orb && sudo apt install orb` |
| aqua-registry | **live** (merged 2026-12-16) | update the registry entry on new releases |
| Docker (GHCR) | built by `.github/workflows/docker.yml` on tags | `docker run --rm ghcr.io/hamuz-git/orb` |
| Chocolatey | files ready in `choco/` | you: account + API key, then moderation |
| Void Linux (xbps) | files ready in `void/`; `xbps-src pkg orb` passed | PR to `void-packages` |
| Alpine (apk) | files ready in `alpine/`; `abuild -r` passed | MR on GitLab `alpine/aports` |
| Gentoo (emerge) | files ready in `gentoo/` (not built on Gentoo) | PR to `gentoo/guru` |
| FreeBSD (pkg) | files ready in `freebsd/` (not tested on FreeBSD) | Bugzilla / ports PR |
| NetBSD (pkgin) | files ready in `netbsd/` (not tested on NetBSD) | pkgsrc PR |
| macOS (port) | file ready in `macports/` (not tested on macOS) | MacPorts Trac |

Everything here needs the repository to be **public**.

## Automatic: native Linux packages

`.goreleaser.yaml` has an `nfpms:` block, so every release contains:

```
orb_{amd64,arm64}.deb             Debian, Ubuntu, Mint
orb_{amd64,arm64}.rpm             Fedora, RHEL, openSUSE
orb_{amd64,arm64}.apk             Alpine
orb_{amd64,arm64}.pkg.tar.zst     Arch Linux
```

They install `/usr/bin/orb`, `/usr/share/doc/orb/{README.md,LICENSE}` and
recommend `glow`. The names do not contain the version, so
`releases/latest/download/orb_amd64.deb` always points at the newest one.

They are **not PGP-signed**. On Fedora 41 and newer `rpm` requires a
signature, so users there should use the live COPR repository:

```sh
sudo dnf copr enable hamuz/orb
sudo dnf install orb
```

or install the standalone file with
`sudo rpm -i --nosignature --nodeps orb_amd64.rpm`.

To check a release before publishing it:

```sh
goreleaser release --clean --snapshot   # writes everything to dist/
```

## Homebrew tap

Live at [Hamuz-git/homebrew-tap](https://github.com/Hamuz-git/homebrew-tap) and
mirrored in `homebrew/orb.rb`. For a new version, update `version` and the four
`sha256` values, which come from the release `checksums.txt`:

```
orb_darwin_amd64.tar.gz   Intel macOS
orb_darwin_arm64.tar.gz   Apple Silicon
orb_linux_amd64.tar.gz    Linux x86-64
orb_linux_arm64.tar.gz    Linux ARM64
```

```sh
brew install Hamuz-git/tap/orb
```

## Scoop bucket

Live at [Hamuz-git/scoop-bucket](https://github.com/Hamuz-git/scoop-bucket) and
mirrored in `scoop/orb.json`. For a new version, update `version`, both `url`s
(`v$version` inside them) and both `hash` values from `checksums.txt`.

```powershell
scoop bucket add hamuz https://github.com/Hamuz-git/scoop-bucket
scoop install orb
```

## winget

Manifests are in `winget/` (schema 1.28.0, portable zip installer). The branch
`orb-1.0` is already pushed to the fork `Hamuz-git/winget-pkgs` and the pull
request is open:
[microsoft/winget-pkgs#504101](https://github.com/microsoft/winget-pkgs/pull/504101).

For a new version, copy `winget/` to
`manifests/h/Hamuz/Orb/<version>/`, update the version, URLs and both
`InstallerSha256` values, then push to a new branch of the fork and open a pull
request titled `New version: Hamuz.Orb version <version>`.

The first contribution needs the Microsoft CLA, which the bot links in a
comment on the pull request.

## AUR (Arch): `orb-bin`

Files are ready in `aur/PKGBUILD` and `aur/.SRCINFO`, with the checksums of the
v1.0 archives already filled in.

**Status (December 2026): AUR registration is globally paused** after the
malicious-package incident, and new accounts cannot be created; there is no
published ETA. The files below are tested with `makepkg` and can be pushed as
soon as registration reopens, or handed to an existing maintainer through the
`aur-general` mailing list.

1. Create an account on aur.archlinux.org and add your SSH public key in *My
   Account → SSH Public Key*.
2. Clone the empty package and copy the two files:

   ```sh
   git clone ssh://aur@aur.archlinux.org/orb-bin.git
   cd orb-bin
   cp ~/Coding/Orb/packaging/aur/PKGBUILD ~/Coding/Orb/packaging/aur/.SRCINFO .
   ```

3. Test it: `makepkg -si`
4. Publish:

   ```sh
   git add PKGBUILD .SRCINFO
   git commit -m "orb-bin 1.0-1"
   git push
   ```

Users then run `paru -S orb-bin` or `yay -S orb-bin`.

For a new version: change `pkgver`, run `updpkgsums`, then
`makepkg --printsrcinfo > .SRCINFO`, commit both files.

## COPR (Fedora)

Live at [copr.fedorainfracloud.org/coprs/hamuz/orb](https://copr.fedorainfracloud.org/coprs/hamuz/orb/).
Users install with:

```sh
sudo dnf copr enable hamuz/orb
sudo dnf install orb
```

`copr/orb.spec` does not compile anything: it repackages the release binary, so
the package is byte-identical to the tested release binary and does not depend
on the Go version of the Fedora chroot. Chroots: Fedora 43, 44 and 45, x86_64
and aarch64 (build
[11478017](https://copr.fedorainfracloud.org/coprs/build/11478017) succeeded on
all six).

For a new version, update `Version` in `orb.spec`, build a new SRPM and upload
it:

```sh
# sources in ~/rpmbuild/SOURCES: orb_linux_amd64.tar.gz and orb_linux_arm64.tar.gz
rpmbuild -bs copr/orb.spec
copr-cli build orb ~/rpmbuild/SRPMS/orb-<version>-1.*.src.rpm
```

## openSUSE (zypper) via OBS

Files are in `obs/`. The package repackages the Linux release binaries, so it
does not compile anything and does not depend on the Go version of the chroot.
`_service` downloads `orb_linux_amd64.tar.gz` and `orb_linux_arm64.tar.gz` from
the GitHub release; `orb.spec` verifies their SHA-256 and installs the binary
matching the build architecture.

Create the project and package on the [Open Build Service](https://build.opensuse.org)
(replace `hamuz` with your OBS username):

```sh
osc meta prj home:hamuz:orb -F obs/project.xml
osc meta pkg home:hamuz:orb orb -F obs/package.xml
osc co home:hamuz:orb orb
cp obs/orb.spec obs/_service obs/orb.changes home:hamuz:orb/orb/
cd home:hamuz:orb/orb
osc add orb.spec _service orb.changes
osc commit -m "Orb 1.0"
```

The project builds Tumbleweed x86_64, Tumbleweed aarch64 and Leap 16.0
x86_64/aarch64. After the first successful build, users install with:

```sh
# Tumbleweed, x86_64
sudo zypper addrepo -f \
  https://download.opensuse.org/repositories/home:/hamuz:/orb/openSUSE_Tumbleweed/ \
  hamuz-orb

# Tumbleweed, aarch64
sudo zypper addrepo -f \
  https://download.opensuse.org/repositories/home:/hamuz:/orb/openSUSE_Tumbleweed_ARM/ \
  hamuz-orb

# Leap 16.0
sudo zypper addrepo -f \
  https://download.opensuse.org/repositories/home:/hamuz:/orb/openSUSE_Leap_16.0/ \
  hamuz-orb

sudo zypper refresh
sudo zypper install orb
```

For a new version, update `Version` in `obs/orb.spec`, the two `path` values in
`obs/_service`, both checksums in `obs/orb.spec` and `obs/orb.changes`, then
commit with `osc`.

## PPA (Ubuntu)

Files are in `ppa/debian` and the package builds from source with the
`golang-go` of the distribution. `go.mod` targets **Go 1.22**, so it builds on
Ubuntu 24.04 and everything newer; the whole `dpkg-buildpackage -b` flow has
been tested on noble (Go 1.22.2).

The PPA is live at [`ppa:hamuz/orb`](https://launchpad.net/~hamuz/+archive/ubuntu/orb).
Source `orb 1.0` built successfully for noble and the repository index is
published.

Install on Ubuntu 24.04 (noble):

```sh
sudo add-apt-repository ppa:hamuz/orb
sudo apt update
sudo apt install orb
orb help
```

For other series (e.g. Resolute 26.04) copy the published package from noble:

1. https://launchpad.net/~hamuz/+archive/ubuntu/orb/+copy-packages
2. source `orb 1.0` from **noble** → destination **Resolute**
3. tick **Rebuild the copied sources** → **Copy packages**

`debian/rules` overrides `dh_dwz`: the tool cannot read the compressed DWARF
sections of a Go binary and aborts the build otherwise.

## aqua-registry

Merged on 2026-12-16:
[aquaproj/aqua-registry#66176](https://github.com/aquaproj/aqua-registry/pull/66176).
It covers Linux, macOS and Windows on amd64/arm64 and verifies the archives with
`checksums.txt`:

```sh
aqua g -i Hamuz-git/Orb
orb help
```

The registry entry maps the lowercase `orb` binary explicitly, because the
repository name is `Orb`. The scaffold commit was generated with `argd s` and
tested with `argd t` on all six supported environments. For a new version,
update `pkgs/Hamuz-git/Orb/registry.yaml` and `pkg.yaml` in aqua-registry
with a pull request.

## Docker (GHCR)

`Dockerfile` builds a small Alpine image with the static `orb` binary and an
updated `apk` index. `.github/workflows/docker.yml` publishes
`ghcr.io/hamuz-git/orb` on every `v*` tag (linux/amd64 and linux/arm64) and can
be run manually from the Actions tab. The image inherits the repository's
license and `ENTRYPOINT ["orb"]`.

```sh
docker run --rm ghcr.io/hamuz-git/orb help
docker run --rm ghcr.io/hamuz-git/orb search vim
```

If the package is private after the first push, set its visibility to public in
the repository's Packages settings.

## Chocolatey

Files are in `choco/` (`orb.nuspec` and `tools/chocolateyinstall.ps1`). The
script downloads the Windows zip, checks the SHA-256 and creates the `orb` shim.
It has not been run, because Chocolatey needs Windows.

1. Create an account on community.chocolatey.org and copy the API key.
2. Update the version, the two checksums and the release notes URL in
   `choco/orb.nuspec` and `choco/tools/chocolateyinstall.ps1`.
3. Test locally in an elevated PowerShell: `choco pack` then
   `choco install orb -s . -f`
4. Push: `choco push orb.1.0.nupkg --source https://push.chocolatey.org/ --api-key <key>`

The package goes through moderation, which can take a few days.

## Additional distributions (files ready, not submitted)

These packages all build Orb from the v1.0 source archive. The tag predates
commit `12304fb`, which only changed `go.mod` from `go 1.27.3` to `go 1.22`
(no Go source changed, and Orb has no external dependencies), so the packages
lower that directive where the build uses Go modules. Each folder has a
`README.md` with the exact submission commands.

- **Void Linux (xbps)**: `void/template`. Tested with `xbps-src pkg orb` in a
  Void container; produced `orb-1.0_1.x86_64.xbps`, static binary, `orb help`
  works. Submit a PR to `void-packages`.
- **Alpine (apk)**: `alpine/APKBUILD`. Tested on Alpine 3.22 with `abuild -r`;
  `orb-1.0-r0.apk` and `orb-doc-1.0-r0.apk` built, installed and `orb help`
  works. Submit an MR on GitLab `alpine/aports` (requires a GitLab account).
- **Gentoo (emerge)**: `gentoo/orb-1.0.ebuild` and `Manifest` for the GURU
  overlay. Only syntax-checked (`bash -n`); needs a Gentoo/`pkgcheck` test.
  Submit a PR to `gentoo/guru`.
- **FreeBSD (pkg)**: `freebsd/` (`Makefile`, `distinfo`, `pkg-descr`). Builds
  in GOPATH mode because the `v1.0` tag is not valid semver. Not tested on
  FreeBSD; run `make makesum`, `make stage` and `portlint` before submitting.
- **NetBSD (pkgin)**: `netbsd/pkgsrc/sysutils/orb/`. Not tested on NetBSD; run
  `make install` and `pkglint` before submitting.
- **macOS (port)**: `macports/Portfile`. Not tested; needs `port lint` and a
  Trac ticket.

## What is not planned

- **Snap and Flatpak**: both sandbox the app. Orb has to run `apt`, `pacman`,
  `brew`, `sudo` and read the real system, so inside a sandbox it cannot work.
- **homebrew-core**: it requires notability criteria (stars, downloads,
  dependents) that a new project does not meet. The tap is the supported route.

## Version bump checklist

1. Tag and release: `git tag -a v<version> -m "Orb v<version>" && git push origin v<version>`
2. Wait for the GitHub Actions run to attach the archives, the packages and
   `checksums.txt`.
3. Update `homebrew/orb.rb` (version + 4 checksums) and push it to the tap.
4. Update `scoop/orb.json` (version + 2 hashes) and push it to the bucket.
5. Add `winget/` to `manifests/h/Hamuz/Orb/<version>/` and open a pull request.
6. Update `aur/PKGBUILD` (`pkgver`, `updpkgsums`, `.SRCINFO`) and push.
7. Update `Version` in `copr/orb.spec` and rebuild the COPR project.
8. Update `Version`, `obs/orb.spec`, the `_service` paths and checksums, and
   `obs/orb.changes`, then commit with `osc`.
9. Update the version and the dates in `ppa/debian/changelog` and upload.
10. Update `choco/` and push.
11. Update the source packages: `void/template` (version and `checksum`),
    `alpine/APKBUILD` (version and `sha512sums`), `gentoo/orb-<version>.ebuild`
    + `Manifest`, `freebsd/` (version and `distinfo`), `netbsd/` (version and
    `distinfo`) and `macports/Portfile` (version and checksums).

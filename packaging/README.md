# Publishing Orb

Every channel installs the binaries that GoReleaser puts in the GitHub release, or builds from the source tag.
First publish the release (`git tag v1.0.0 && git push origin v1.0.0`), then the channels.

Everything here needs the repository to be **public**.

## AUR (Arch): `orb-bin`

1. Create an account on aur.archlinux.org and add your SSH key.
2. Clone the empty package: `git clone ssh://aur@aur.archlinux.org/orb-bin.git`
3. Copy `aur/PKGBUILD` in it. Fix the email.
4. Compute the checksums: `updpkgsums`
5. Test: `makepkg -si`
6. Create `.SRCINFO`: `makepkg --printsrcinfo > .SRCINFO`
7. `git add PKGBUILD .SRCINFO && git commit -m "orb-bin 1.0.0" && git push`

## PPA (Ubuntu)

1. Create a Launchpad account, a PGP key and a PPA.
2. Copy the `ppa/debian` folder into the root of the repository (so you have `debian/` next to `cmd/`).
3. Fix the email in `debian/control`, `debian/changelog` and `debian/copyright`.
4. The `golang-go` of the Ubuntu series you target must be at least as new as the `go` line of `go.mod`. If it is not, lower that line or build with a newer Go package.
5. Build and sign the source package: `debuild -S -sa`
6. Upload it: `dput ppa:<your-launchpad-user>/orb ../orb_1.0.0_source.changes`

## COPR (Fedora)

1. Create a project on copr.fedorainfracloud.org (chroots: the Fedora versions you want).
2. Fix the email in `copr/orb.spec`.
3. Add a package built from the spec: either upload it or use the "SCM" source pointing at the repository.
4. Users install it with `sudo dnf copr enable <your-copr-user>/orb && sudo dnf install orb`.

## Homebrew tap

1. Create a public repository named `homebrew-tap` in your GitHub account.
2. Put `homebrew/orb.rb` in it, in a folder named `Formula`.
3. Replace each `REPLACE_WITH_THE_SHA256_OF_THIS_FILE` with the real checksum: it is in the `checksums.txt` of the release.
4. Users install it with `brew install Hamuz-git/tap/orb`.

## Other systems

For Void, Alpine, Gentoo, FreeBSD, NetBSD and Windows there is no package yet: users install the binary with
`scripts/install.sh` or `scripts/install.ps1`, or download it from the release. Packages for those systems
(a winget manifest, a Chocolatey package, an APKBUILD, an ebuild...) are still to be decided.

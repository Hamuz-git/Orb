# Void Linux (xbps)

Template for `void-packages`: `template` builds `orb` from source with
`build_style=go`, restricted to `x86_64` and `aarch64`.

Tested on 2026-12-16 in a `voidlinux/voidlinux` container: `./xbps-src pkg orb`
built `orb-1.0_1.x86_64.xbps`; the package contains the static `orb` binary,
the license and the README, and `orb help` works.

The `v1.0` archive asks for Go 1.27.3 in `go.mod`. `post_patch` lowers the
directive to Go 1.22 because the Go source is unchanged since the Go 1.22
compatibility check and Orb has no external dependencies.

## Submit

1. Fork and clone <https://github.com/void-linux/void-packages>.
2. Copy the template and build it:

   ```sh
   mkdir -p srcpkgs/orb
   cp ~/Coding/Orb/packaging/void/template srcpkgs/orb/template
   ./xbps-src binary-bootstrap      # once
   ./xbps-src pkg orb
   ```

3. Commit and open a pull request:

   ```sh
   git checkout -b orb
   git add srcpkgs/orb/template
   git commit -m "New package: orb-1.0"
   git push origin orb
   ```

For a new version, update `version`, refresh `checksum` with
`sha256sum` on the new GitHub tag archive and keep `revision=1`.

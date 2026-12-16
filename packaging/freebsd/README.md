# FreeBSD (pkg)

`Makefile`, `distinfo` and `pkg-descr` are ready for `sysutils/orb/`.

The `v1.0` tag is not valid semver, so it cannot be fetched through the Go
module proxy. The port uses `USE_GITHUB` with `USES=go:1.22+` (GOPATH mode) and
builds `./cmd/orb`; `GO111MODULE=off` ignores the Go 1.27.3 directive in the
v1.0 `go.mod`.

This has not been tested on FreeBSD. Do a dry run on a FreeBSD machine:

```sh
cd /usr/ports/sysutils/orb
make makesum          # regenerates distinfo and its TIMESTAMP
make stage
make check-plist
portlint -AC
```

## Submit

1. Copy the files to `/usr/ports/sysutils/orb/`.
2. Run the checks above.
3. Create a patch with `make -C /usr/ports/sysutils/orb maintainer` or
   `git format-patch` in a `freebsd-ports` checkout.
4. Open a pull request on <https://github.com/freebsd/freebsd-ports> or attach
   the patch to a PR on <https://bugs.freebsd.org> (a Bugzilla account is
   needed).

# NetBSD (pkgin) — pkgsrc

Files for `pkgsrc/sysutils/orb/`: `Makefile`, `DESCR`, `PLIST` and `distinfo`.
The package builds from the GitHub tag archive; `SUBST` lowers the Go 1.27.3
directive of the v1.0 `go.mod` to Go 1.22.

This has not been tested on NetBSD.

## Submit

1. Fork or clone pkgsrc and copy the directory to `sysutils/orb/`:

   ```sh
   mkdir -p sysutils/orb
   cp ~/Coding/Orb/packaging/netbsd/pkgsrc/sysutils/orb/* sysutils/orb/
   ```

2. Test and lint the package:

   ```sh
   cd sysutils/orb
   make checksum
   make install
   pkglint
   ```

3. Create a pull request against <https://github.com/NetBSD/pkgsrc> or send the
   `pkgsrc` diff to the `tech-pkg` mailing list. A GitHub account is needed for
   the pull request route.

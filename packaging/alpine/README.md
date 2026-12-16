# Alpine Linux (apk)

`APKBUILD` builds `orb` from source with the distribution `go` package.

Tested on 2026-12-16 on Alpine 3.22: `abuild checksum` and `abuild -r` built
`orb-1.0-r0.apk` and `orb-doc-1.0-r0.apk`; installing the package and running
`orb help` worked.

`prepare()` lowers the `go.mod` directive from Go 1.27.3 to Go 1.22 because
Orb has no external dependencies and the Go source builds with Go 1.22.

## Submit

1. Fork <https://gitlab.alpinelinux.org/alpine/aports> and clone it.
2. Put the file in `testing/orb/APKBUILD` (new packages enter `testing` first).
3. Build as a non-root user:

   ```sh
   abuild-keygen -a -i
   abuild checksum
   abuild -r
   ```

4. Commit and open a merge request from a branch:

   ```sh
   git checkout -b orb
   git add testing/orb/APKBUILD
   git commit -m "testing/orb: new aport"
   git push origin orb
   ```

This needs a GitLab account. If `abuild` is run outside the `abuild` group, add
the user to that group (`doas addgroup <user> abuild`).

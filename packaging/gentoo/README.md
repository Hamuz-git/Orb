# Gentoo (emerge) — GURU overlay

`orb-1.0.ebuild`, `metadata.xml` and `Manifest` are ready for the
[GURU overlay](https://codeberg.org/gentoo/guru), under `app-admin/orb/`.

Only `bash -n` has been run on the ebuild; there is no Gentoo system to test it
on yet. The ebuild inherits `go-module` and `src_prepare()` lowers the Go 1.27.3
directive of the v1.0 source to Go 1.22, since the Go code has no external
dependencies and is unchanged since the Go 1.22 build check.

## Submit

1. Fork and clone <https://codeberg.org/gentoo/guru>.
2. Copy the files to `app-admin/orb/`:

   ```sh
   mkdir -p app-admin/orb
   cp ~/Coding/Orb/packaging/gentoo/orb-1.0.ebuild ~/Coding/Orb/packaging/gentoo/metadata.xml ~/Coding/Orb/packaging/gentoo/Manifest app-admin/orb/
   ```

3. Regenerate the manifest and run the linter:

   ```sh
   cd app-admin/orb
   pkgdev manifest
   pkgcheck scan --net
   ```

4. Commit with the DCO sign-off and open a pull request:

   ```sh
   git checkout -b orb
   git add app-admin/orb
   git commit --signoff -m "app-admin/orb: new package, add 1.0"
   git push origin orb
   ```

This needs a Codeberg account. GURU requires the DCO line and, on the committer
side, signed commits; the existing SSH signing key can sign them.

# macOS (MacPorts)

`Portfile` is ready for `sysutils/orb/`. It builds `./cmd/orb` from source with
the `golang` portgroup. The portgroup's default offline build runs in GOPATH
mode, so `GO111MODULE=off` ignores the Go 1.27.3 directive in the v1.0
`go.mod`; the source only needs Go 1.22.

This has not been tested: it needs macOS and MacPorts.

## Submit

1. Copy the `Portfile` into a local ports tree under `sysutils/orb/Portfile`.
2. Test and lint it:

   ```sh
   cd sysutils/orb
   sudo port lint --nitpick
   sudo port install
   sudo port test orb
   ```

3. Attach the `Portfile` to a new ticket on
   <https://trac.macports.org/newticket> (a Trac account is needed) and set the
   `port` category to `sysutils`. A committer reviews and merges it.

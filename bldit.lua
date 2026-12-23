bldit_version   = "1.2.0"
package_version = "1.0"

dependencies = {}

targets = {
  default = {
    dependencies = {},
    build = function()
      return os.execute("go build -o orb ./cmd/orb")
    end,
    install = function()
      return os.execute("mkdir -p "..prefix.."/bin && install -m 755 orb "..prefix.."/bin/orb")
    end,
    uninstall = function()
      return os.execute("rm -f "..prefix.."/bin/orb")
    end,
  },
  quiet = {
    dependencies = {},
    build = function()
      return os.execute("go build -o orb ./cmd/orb >/tmp/pkgit_build.log 2>&1")
    end,
    install = function()
      return os.execute("mkdir -p "..prefix.."/bin && install -m 755 orb "..prefix.."/bin/orb >/tmp/pkgit_build.log 2>&1")
    end,
    uninstall = function()
      return os.execute("rm -f "..prefix.."/bin/orb")
    end,
  },
}

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"time"
)

const (
	lookupTimeout = 10 * time.Second
	searchTimeout = 15 * time.Second
	listTimeout   = 30 * time.Second
)

// managerKind decides the order of use and the failure rules of updateall.
type managerKind int

const (
	kindSystem managerKind = iota // pacman, apt, dnf, brew...
	kindHelper                    // paru, yay, mist, opi: they work on top of a system manager
	kindUser                      // flatpak, snap, mas: not part of the system itself
)

type lookupStatus int

const (
	statusFound lookupStatus = iota
	statusMissing
	statusTimeout
)

// pkgInfo describes a package as a manager sees it.
type pkgInfo struct {
	target  string // the name to pass to the manager (flatpak needs the application ID)
	version string
	origin  string // official repository, AUR, flathub...
}

// listEntry is one installed package.
type listEntry struct {
	name    string
	version string
}

// backend is everything Orb needs to know about one package manager.
type backend struct {
	name    string   // the name shown to the user and used with --from
	program string   // the program to look for in the PATH, when it differs from name
	oses    []string // the operating systems it makes sense on (empty = any)
	kind    managerKind
	sudo    bool     // true when the commands that change the system need sudo in front
	covers  []string // the managers whose work this one already does

	// actions maps an Orb action to the commands that do it. Every command starts with
	// its program. The package name goes where the argument "{pkg}" is, or at the end of
	// the last command. A missing action means "not supported by this manager".
	actions map[string][][]string

	// infoInstalledOnly is true when "info" only works for installed packages.
	infoInstalledOnly bool

	// available and installed may be nil: then Orb assumes the package may be there.
	available func(pkg string) (pkgInfo, lookupStatus) // is it available to install?
	installed func(pkg string) (pkgInfo, lookupStatus) // is it installed?
	parseList func(output string) []listEntry          // parses the output of the "list" action
}

// binary is the program to look for in the PATH.
func (b backend) binary() string {
	if b.program != "" {
		return b.program
	}
	return b.name
}

// backends are listed in the order of use: system managers first,
// then helpers, then user-level managers.
var backends = []backend{
	pacmanFamily("pacman", kindSystem, true, nil),
	aptBackend(),
	dnfBackend(),
	zypperBackend(),
	emergeBackend(),
	xbpsBackend(),
	apkBackend(),
	pkgBackend(),
	pkginBackend(),
	brewBackend(),
	portBackend(),
	wingetBackend(),
	chocoBackend(),
	pacmanFamily("paru", kindHelper, false, []string{"pacman", "yay"}),
	pacmanFamily("yay", kindHelper, false, []string{"pacman"}),
	mistBackend(),
	opiBackend(),
	coprBackend(),
	flatpakBackend(),
	snapBackend(),
	masBackend(),
}

// step builds one command; one builds an action made of a single command.
func step(program string, args ...string) []string {
	return append([]string{program}, args...)
}

func one(program string, args ...string) [][]string {
	return [][]string{step(program, args...)}
}

// ---------- the managers ----------

// pacmanFamily builds pacman and the helpers that speak its language (paru, yay).
func pacmanFamily(name string, kind managerKind, sudo bool, covers []string) backend {
	return backend{
		name:   name,
		kind:   kind,
		sudo:   sudo,
		covers: covers,
		actions: map[string][][]string{
			"install":    one(name, "-S", "--noconfirm"),
			"remove":     one(name, "-R", "--noconfirm"),
			"removedeps": one(name, "-Rs", "--noconfirm"),
			"update":     one(name, "-S", "--noconfirm"),
			"updateall":  one(name, "-Syu", "--noconfirm"),
			"refresh":    one(name, "-Sy"),
			"info":       one(name, "-Si"),
			"list":       one(name, "-Q"),
			"search":     one(name, "-Ss"),
		},
		available: infoQuery{command: step(name, "-Si"), versionKeys: []string{"Version"}, originKeys: []string{"Repository"}}.run,
		installed: infoQuery{command: step(name, "-Qi"), versionKeys: []string{"Version"}, origin: "installed"}.run,
		parseList: parseWordsList,
	}
}

// Debian and Ubuntu.
func aptBackend() backend {
	return backend{
		name: "apt",
		kind: kindSystem,
		sudo: true,
		actions: map[string][][]string{
			"install":    one("apt", "install", "-y"),
			"remove":     one("apt", "remove", "-y"),
			"removedeps": one("apt", "remove", "--autoremove", "-y"),
			"update":     one("apt", "install", "--only-upgrade", "-y"),
			"updateall":  {step("apt", "update"), step("apt", "full-upgrade", "-y")},
			"refresh":    one("apt", "update"),
			"info":       one("apt", "show"),
			"list":       one("dpkg-query", "-W", "-f=${Package} ${Version}\\n"),
			"search":     one("apt", "search"),
		},
		available: aptAvailable,
		installed: aptInstalled,
		parseList: parseWordsList,
	}
}

func aptAvailable(pkg string) (pkgInfo, lookupStatus) {
	return infoQuery{command: step("apt", "show"), versionKeys: []string{"Version"}, origin: "apt"}.run(pkg)
}

func aptInstalled(pkg string) (pkgInfo, lookupStatus) {
	return infoQuery{command: step("dpkg", "-s"), versionKeys: []string{"Version"}, origin: "installed"}.run(pkg)
}

// mist is the helper for the MPR (makedeb Package Repository): the AUR of Debian and Ubuntu.
// It is a wrapper of apt, so it covers apt for the actions it supports.
func mistBackend() backend {
	return backend{
		name:   "mist",
		kind:   kindHelper,
		covers: []string{"apt"},
		actions: map[string][][]string{
			"install":   one("mist", "install"),
			"remove":    one("mist", "remove"),
			"updateall": {step("mist", "update"), step("mist", "upgrade")},
			"refresh":   one("mist", "update"),
			"info":      one("apt", "show"),
			"list":      one("dpkg-query", "-W", "-f=${Package} ${Version}\\n"),
			"search":    one("mist", "search"),
		},
		available: mistAvailable,
		installed: aptInstalled,
		parseList: parseWordsList,
	}
}

func mistAvailable(pkg string) (pkgInfo, lookupStatus) {
	info, status := aptAvailable(pkg)
	if status == statusMissing {
		// Not in APT: it may still be in the MPR, which Orb cannot ask.
		return pkgInfo{target: pkg, origin: "MPR?"}, statusFound
	}
	return info, status
}

// Fedora.
func dnfBackend() backend {
	return backend{
		name: "dnf",
		kind: kindSystem,
		sudo: true,
		actions: map[string][][]string{
			"install":    one("dnf", "install", "-y"),
			"remove":     one("dnf", "remove", "-y"),
			"removedeps": one("dnf", "remove", "-y", "--setopt=clean_requirements_on_remove=True"),
			"update":     one("dnf", "upgrade", "-y"),
			"updateall":  one("dnf", "upgrade", "-y", "--refresh"),
			"refresh":    one("dnf", "makecache"),
			"info":       one("dnf", "info"),
			"list":       one("rpm", "-qa", "--qf", "%{NAME} %{VERSION}-%{RELEASE}\\n"),
			"search":     one("dnf", "search"),
		},
		available: dnfAvailable,
		installed: rpmInstalled,
		parseList: parseWordsList,
	}
}

func dnfAvailable(pkg string) (pkgInfo, lookupStatus) {
	return infoQuery{command: step("dnf", "info"), versionKeys: []string{"Version"}, originKeys: []string{"Repository", "From repo"}}.run(pkg)
}

func rpmInstalled(pkg string) (pkgInfo, lookupStatus) {
	return infoQuery{command: step("rpm", "-qi"), versionKeys: []string{"Version"}, origin: "installed"}.run(pkg)
}

// copr-cli searches the COPR repositories of Fedora.
func coprBackend() backend {
	return backend{
		name:    "copr",
		program: "copr-cli",
		kind:    kindHelper,
		actions: map[string][][]string{
			"search": one("copr-cli", "search"),
		},
	}
}

// openSUSE.
func zypperBackend() backend {
	return backend{
		name: "zypper",
		kind: kindSystem,
		sudo: true,
		actions: map[string][][]string{
			"install":    one("zypper", "--non-interactive", "install"),
			"remove":     one("zypper", "--non-interactive", "remove"),
			"removedeps": one("zypper", "--non-interactive", "remove", "--clean-deps"),
			"update":     one("zypper", "--non-interactive", "update"),
			"updateall":  one("zypper", "--non-interactive", "dup"),
			"refresh":    one("zypper", "--non-interactive", "refresh"),
			"info":       one("zypper", "info"),
			"list":       one("rpm", "-qa", "--qf", "%{NAME} %{VERSION}-%{RELEASE}\\n"),
			"search":     one("zypper", "search"),
		},
		available: zypperAvailable,
		installed: rpmInstalled,
		parseList: parseWordsList,
	}
}

func zypperAvailable(pkg string) (pkgInfo, lookupStatus) {
	return infoQuery{command: step("zypper", "info"), versionKeys: []string{"Version"}, originKeys: []string{"Repository"}}.run(pkg)
}

// opi searches and installs packages from the openSUSE Build Service and Packman.
// It is interactive on purpose: it shows its results and lets you choose.
func opiBackend() backend {
	return backend{
		name: "opi",
		kind: kindHelper,
		actions: map[string][][]string{
			"install": one("opi"),
		},
	}
}

// Gentoo.
func emergeBackend() backend {
	return backend{
		name: "emerge",
		kind: kindSystem,
		sudo: true,
		actions: map[string][][]string{
			"install":    one("emerge"),
			"remove":     one("emerge", "--unmerge"),
			"removedeps": {step("emerge", "--unmerge", "{pkg}"), step("emerge", "--depclean")},
			"update":     one("emerge", "--update", "--deep"),
			"updateall":  {step("emerge", "--sync"), step("emerge", "--update", "--deep", "--newuse", "@world")},
			"refresh":    one("emerge", "--sync"),
			"info":       one("emerge", "--pretend", "--verbose"),
			"list":       one("qlist", "-Iv"),
			"search":     one("emerge", "--search"),
		},
		parseList: parseNameVersionList,
	}
}

// Void Linux.
func xbpsBackend() backend {
	return backend{
		name:    "xbps",
		program: "xbps-install",
		kind:    kindSystem,
		sudo:    true,
		actions: map[string][][]string{
			"install":    one("xbps-install", "-y"),
			"remove":     one("xbps-remove", "-y"),
			"removedeps": one("xbps-remove", "-Ry"),
			"update":     one("xbps-install", "-uy"),
			"updateall":  one("xbps-install", "-Syu"),
			"refresh":    one("xbps-install", "-S"),
			"info":       one("xbps-query", "-R"),
			"list":       one("xbps-query", "-l"),
			"search":     one("xbps-query", "-Rs"),
		},
		available: infoQuery{command: step("xbps-query", "-R"), versionKeys: []string{"pkgver"}, originKeys: []string{"repository"}}.run,
		installed: infoQuery{command: step("xbps-query"), versionKeys: []string{"pkgver"}, origin: "installed"}.run,
		parseList: parseXbpsList,
	}
}

// Alpine Linux. "apk del" already removes the dependencies that are no longer needed.
func apkBackend() backend {
	return backend{
		name: "apk",
		kind: kindSystem,
		sudo: true,
		actions: map[string][][]string{
			"install":    one("apk", "add"),
			"remove":     one("apk", "del"),
			"removedeps": one("apk", "del"),
			"update":     one("apk", "add", "-u"),
			"updateall":  {step("apk", "update"), step("apk", "upgrade")},
			"refresh":    one("apk", "update"),
			"info":       one("apk", "info"),
			"list":       one("apk", "list", "-I"),
			"search":     one("apk", "search"),
		},
		infoInstalledOnly: true,
		available:         wordsQuery{command: step("apk", "search", "-e", "-v"), splitName: true, origin: "apk"}.run,
		installed:         wordsQuery{command: step("apk", "info", "-e"), origin: "installed"}.run,
		parseList:         parseNameVersionList,
	}
}

// FreeBSD.
func pkgBackend() backend {
	return backend{
		name: "pkg",
		oses: []string{"freebsd"},
		kind: kindSystem,
		sudo: true,
		actions: map[string][][]string{
			"install":    one("pkg", "install", "-y"),
			"remove":     one("pkg", "delete", "-y"),
			"removedeps": {step("pkg", "delete", "-y", "{pkg}"), step("pkg", "autoremove", "-y")},
			"update":     one("pkg", "upgrade", "-y"),
			"updateall":  {step("pkg", "update"), step("pkg", "upgrade", "-y")},
			"refresh":    one("pkg", "update"),
			"info":       one("pkg", "info"),
			"list":       one("pkg", "query", "%n %v"),
			"search":     one("pkg", "search"),
		},
		infoInstalledOnly: true,
		installed:         wordsQuery{command: step("pkg", "query", "%n %v"), origin: "installed"}.run,
		parseList:         parseWordsList,
	}
}

// NetBSD and other systems with pkgsrc.
func pkginBackend() backend {
	return backend{
		name: "pkgin",
		kind: kindSystem,
		sudo: true,
		actions: map[string][][]string{
			"install":    one("pkgin", "-y", "install"),
			"remove":     one("pkgin", "-y", "remove"),
			"removedeps": {step("pkgin", "-y", "remove", "{pkg}"), step("pkgin", "-y", "autoremove")},
			"updateall":  {step("pkgin", "update"), step("pkgin", "-y", "upgrade")},
			"refresh":    one("pkgin", "update"),
			"info":       one("pkgin", "show-descr"),
			"list":       one("pkgin", "list"),
			"search":     one("pkgin", "search"),
		},
		parseList: parseNameVersionList,
	}
}

// Homebrew never runs as root.
func brewBackend() backend {
	return backend{
		name: "brew",
		kind: kindSystem,
		actions: map[string][][]string{
			"install":    one("brew", "install"),
			"remove":     one("brew", "uninstall"),
			"removedeps": {step("brew", "uninstall", "{pkg}"), step("brew", "autoremove")},
			"update":     one("brew", "upgrade"),
			"updateall":  {step("brew", "update"), step("brew", "upgrade")},
			"refresh":    one("brew", "update"),
			"info":       one("brew", "info"),
			"list":       one("brew", "list", "--versions"),
			"search":     one("brew", "search"),
		},
		available: brewAvailable,
		installed: wordsQuery{command: step("brew", "list", "--versions"), origin: "installed"}.run,
		parseList: parseWordsList,
	}
}

// brewAvailable reads the first line of "brew info", like "==> vlc: stable 3.0.20 (bottled)".
func brewAvailable(pkg string) (pkgInfo, lookupStatus) {
	out, err := capture(lookupTimeout, "brew", "info", pkg)
	if err == errTimeout {
		return pkgInfo{}, statusTimeout
	}
	if err != nil {
		return pkgInfo{}, statusMissing
	}
	info := pkgInfo{target: pkg, origin: "homebrew"}
	first := strings.TrimSpace(strings.SplitN(out, "\n", 2)[0])
	first = strings.TrimPrefix(first, "==> ")
	if _, rest, found := strings.Cut(first, ":"); found {
		for _, word := range strings.Fields(rest) {
			if word[0] >= '0' && word[0] <= '9' {
				info.version = word
				break
			}
		}
	}
	return info, statusFound
}

// MacPorts.
func portBackend() backend {
	return backend{
		name: "port",
		oses: []string{"darwin"},
		kind: kindSystem,
		sudo: true,
		actions: map[string][][]string{
			"install":    one("port", "-N", "install"),
			"remove":     one("port", "-N", "uninstall"),
			"removedeps": one("port", "-N", "uninstall", "--follow-dependencies"),
			"update":     one("port", "-N", "upgrade"),
			"updateall":  {step("port", "selfupdate"), step("port", "-N", "upgrade", "outdated")},
			"refresh":    one("port", "selfupdate"),
			"info":       one("port", "info"),
			"list":       one("port", "installed"),
			"search":     one("port", "search"),
		},
		available: portAvailable,
		installed: portInstalled,
		parseList: parsePortList,
	}
}

// portAvailable reads the first line of "port info", like "vlc @3.0.20 (multimedia)".
func portAvailable(pkg string) (pkgInfo, lookupStatus) {
	out, err := capture(lookupTimeout, "port", "info", pkg)
	if err == errTimeout {
		return pkgInfo{}, statusTimeout
	}
	if err != nil {
		return pkgInfo{}, statusMissing
	}
	info := pkgInfo{target: pkg, origin: "macports"}
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && strings.HasPrefix(fields[1], "@") {
			info.version = strings.TrimPrefix(fields[1], "@")
			return info, statusFound
		}
	}
	return pkgInfo{}, statusMissing
}

func portInstalled(pkg string) (pkgInfo, lookupStatus) {
	out, err := capture(lookupTimeout, "port", "installed", pkg)
	if err == errTimeout {
		return pkgInfo{}, statusTimeout
	}
	if err != nil {
		return pkgInfo{}, statusMissing
	}
	entries := parsePortList(out)
	if len(entries) == 0 {
		return pkgInfo{}, statusMissing
	}
	return pkgInfo{target: pkg, version: entries[0].version, origin: "installed"}, statusFound
}

// The Mac App Store: only for updates.
func masBackend() backend {
	return backend{
		name: "mas",
		oses: []string{"darwin"},
		kind: kindUser,
		actions: map[string][][]string{
			"updateall": one("mas", "upgrade"),
		},
	}
}

// Windows. Orb does not ask winget and Chocolatey about single packages: it assumes they may have it.
func wingetBackend() backend {
	agree := []string{"--silent", "--accept-package-agreements", "--accept-source-agreements"}
	return backend{
		name: "winget",
		oses: []string{"windows"},
		kind: kindSystem,
		actions: map[string][][]string{
			"install":   one("winget", append([]string{"install"}, agree...)...),
			"remove":    one("winget", "uninstall", "--silent"),
			"update":    one("winget", append([]string{"upgrade"}, agree...)...),
			"updateall": one("winget", append([]string{"upgrade", "--all"}, agree...)...),
			"refresh":   one("winget", "source", "update"),
			"info":      one("winget", "show"),
			"list":      one("winget", "list"),
			"search":    one("winget", "search"),
		},
		parseList: parseWingetList,
	}
}

func chocoBackend() backend {
	return backend{
		name: "choco",
		oses: []string{"windows"},
		kind: kindSystem,
		actions: map[string][][]string{
			"install":    one("choco", "install", "-y"),
			"remove":     one("choco", "uninstall", "-y"),
			"removedeps": one("choco", "uninstall", "-y", "-x"),
			"update":     one("choco", "upgrade", "-y"),
			"updateall":  one("choco", "upgrade", "all", "-y"),
			"info":       one("choco", "info"),
			"list":       one("choco", "list", "-r"),
			"search":     one("choco", "search", "-r"),
		},
		parseList: parseChocoList,
	}
}

// Flatpak, in user mode: no sudo.
func flatpakBackend() backend {
	return backend{
		name: "flatpak",
		kind: kindUser,
		actions: map[string][][]string{
			"install":   one("flatpak", "install", "-y"),
			"remove":    one("flatpak", "uninstall", "-y"),
			"update":    one("flatpak", "update", "-y"),
			"updateall": one("flatpak", "update", "-y"),
			"refresh":   one("flatpak", "update", "--appstream"),
			"info":      one("flatpak", "info"),
			"list":      one("flatpak", "list", "--app", "--columns=application,version"),
			"search":    one("flatpak", "search"),
		},
		infoInstalledOnly: true,
		available:         flatpakAvailable,
		installed:         flatpakInstalled,
		parseList:         parseFlatpakList,
	}
}

// flatpakAvailable searches the remotes and takes the first result.
func flatpakAvailable(pkg string) (pkgInfo, lookupStatus) {
	out, err := capture(lookupTimeout, "flatpak", "search", "--columns=application,version,remotes", pkg)
	if err == errTimeout {
		return pkgInfo{}, statusTimeout
	}
	if err != nil {
		return pkgInfo{}, statusMissing
	}
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Split(line, "\t")
		app := strings.TrimSpace(fields[0])
		if app == "" || strings.Contains(app, " ") {
			continue // empty line, header or "No matches found"
		}
		info := pkgInfo{target: app}
		if len(fields) > 1 {
			info.version = strings.TrimSpace(fields[1])
		}
		if len(fields) > 2 {
			info.origin = strings.TrimSpace(fields[2])
		}
		return info, statusFound
	}
	return pkgInfo{}, statusMissing
}

// flatpakInstalled looks for an installed app whose ID contains the name.
func flatpakInstalled(pkg string) (pkgInfo, lookupStatus) {
	out, err := capture(lookupTimeout, "flatpak", "list", "--app", "--columns=application,version")
	if err == errTimeout {
		return pkgInfo{}, statusTimeout
	}
	if err != nil {
		return pkgInfo{}, statusMissing
	}
	for _, entry := range parseFlatpakList(out) {
		if strings.Contains(strings.ToLower(entry.name), strings.ToLower(pkg)) {
			return pkgInfo{target: entry.name, version: entry.version, origin: "flatpak"}, statusFound
		}
	}
	return pkgInfo{}, statusMissing
}

// Snap.
func snapBackend() backend {
	return backend{
		name: "snap",
		kind: kindUser,
		sudo: true,
		actions: map[string][][]string{
			"install":   one("snap", "install"),
			"remove":    one("snap", "remove"),
			"update":    one("snap", "refresh"),
			"updateall": one("snap", "refresh"),
			"info":      one("snap", "info"),
			"list":      one("snap", "list"),
			"search":    one("snap", "find"),
		},
		available: infoQuery{command: step("snap", "info"), versionKeys: []string{"latest/stable"}, origin: "snapcraft"}.run,
		installed: wordsQuery{command: step("snap", "list"), skipHeader: true, origin: "installed"}.run,
		parseList: parseSnapList,
	}
}

// ---------- asking a manager about a package ----------

var errTimeout = errors.New("timed out")

// capture runs a program and returns its output, with a time limit.
// The output is always in English (LC_ALL=C), so it can be parsed.
func capture(timeout time.Duration, program string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return "", errTimeout
	}
	return string(out), err
}

// captureAction runs the first command of an action and returns its output.
// It is meant for read-only actions (search, list), so it never uses sudo.
func captureAction(timeout time.Duration, b backend, action, target string) (string, error) {
	commands := buildCommands(b, action, target)
	if len(commands) == 0 {
		return "", fmt.Errorf("%s does not support %q", b.name, action)
	}
	return capture(timeout, commands[0][0], commands[0][1:]...)
}

// infoQuery asks a manager about a package with a command whose output has lines like "Key : value".
// If the command fails, the package is not there.
type infoQuery struct {
	command     []string // the package name is added at the end
	versionKeys []string
	originKeys  []string
	origin      string // used when the output does not tell the origin
}

func (q infoQuery) run(pkg string) (pkgInfo, lookupStatus) {
	args := append(append([]string{}, q.command[1:]...), pkg)
	out, err := capture(lookupTimeout, q.command[0], args...)
	if err == errTimeout {
		return pkgInfo{}, statusTimeout
	}
	if err != nil {
		return pkgInfo{}, statusMissing
	}
	info := pkgInfo{target: pkg, origin: q.origin}
	foundOrigin := false
	for _, line := range strings.Split(out, "\n") {
		key, value, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if info.version == "" && containsFold(q.versionKeys, key) {
			if fields := strings.Fields(value); len(fields) > 0 {
				info.version = fields[0]
			}
		}
		if !foundOrigin && value != "" && containsFold(q.originKeys, key) {
			info.origin = value
			foundOrigin = true
		}
	}
	return info, statusFound
}

// wordsQuery asks a manager about a package with a command whose output is a line of words.
// If the command fails or prints nothing, the package is not there.
type wordsQuery struct {
	command    []string // the package name is added at the end
	skipHeader bool     // the first line is a header
	splitName  bool     // the first word is "name-version"
	origin     string
}

func (q wordsQuery) run(pkg string) (pkgInfo, lookupStatus) {
	args := append(append([]string{}, q.command[1:]...), pkg)
	out, err := capture(lookupTimeout, q.command[0], args...)
	if err == errTimeout {
		return pkgInfo{}, statusTimeout
	}
	if err != nil {
		return pkgInfo{}, statusMissing
	}
	for i, line := range strings.Split(out, "\n") {
		if q.skipHeader && i == 0 {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		info := pkgInfo{target: pkg, origin: q.origin}
		if q.splitName {
			_, info.version = splitNameVersion(fields[0])
		} else if len(fields) > 1 {
			info.version = fields[1]
		}
		return info, statusFound
	}
	return pkgInfo{}, statusMissing
}

func containsFold(list []string, word string) bool {
	for _, item := range list {
		if strings.EqualFold(item, word) {
			return true
		}
	}
	return false
}

// splitNameVersion splits "vlc-3.0.20-r0" into "vlc" and "3.0.20-r0":
// the version starts after the last dash that is followed by a digit.
func splitNameVersion(text string) (string, string) {
	for i := len(text) - 2; i > 0; i-- {
		if text[i] == '-' && text[i+1] >= '0' && text[i+1] <= '9' {
			return text[:i], text[i+1:]
		}
	}
	return text, ""
}

// ---------- reading the output of the "list" action ----------

// parseWordsList reads lines like "name version".
func parseWordsList(output string) []listEntry {
	var entries []listEntry
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		entry := listEntry{name: fields[0]}
		if len(fields) > 1 {
			entry.version = fields[1]
		}
		entries = append(entries, entry)
	}
	return entries
}

// parseNameVersionList reads lines that start with "name-version".
func parseNameVersionList(output string) []listEntry {
	var entries []listEntry
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		name, version := splitNameVersion(fields[0])
		entries = append(entries, listEntry{name: name, version: version})
	}
	return entries
}

// parseXbpsList reads lines like "ii vlc-3.0.20_1 description".
func parseXbpsList(output string) []listEntry {
	var entries []listEntry
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		name, version := splitNameVersion(fields[1])
		entries = append(entries, listEntry{name: name, version: version})
	}
	return entries
}

// parseFlatpakList reads lines like "application<TAB>version".
func parseFlatpakList(output string) []listEntry {
	var entries []listEntry
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Split(line, "\t")
		app := strings.TrimSpace(fields[0])
		if app == "" || strings.Contains(app, " ") {
			continue
		}
		entry := listEntry{name: app}
		if len(fields) > 1 {
			entry.version = strings.TrimSpace(fields[1])
		}
		entries = append(entries, entry)
	}
	return entries
}

// parseSnapList reads the table of "snap list", skipping its header.
func parseSnapList(output string) []listEntry {
	var entries []listEntry
	for i, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if i == 0 || len(fields) < 2 {
			continue
		}
		entries = append(entries, listEntry{name: fields[0], version: fields[1]})
	}
	return entries
}

// parsePortList reads lines like "  vlc @3.0.20_0 (active)".
func parsePortList(output string) []listEntry {
	var entries []listEntry
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && strings.HasPrefix(fields[1], "@") {
			entries = append(entries, listEntry{name: fields[0], version: strings.TrimPrefix(fields[1], "@")})
		}
	}
	return entries
}

// parseChocoList reads lines like "name|version".
func parseChocoList(output string) []listEntry {
	var entries []listEntry
	for _, line := range strings.Split(output, "\n") {
		name, version, found := strings.Cut(strings.TrimSpace(line), "|")
		if !found || name == "" {
			continue
		}
		entries = append(entries, listEntry{name: name, version: version})
	}
	return entries
}

// parseWingetList reads the table of "winget list": the columns are found from the header.
func parseWingetList(output string) []listEntry {
	lines := strings.Split(output, "\n")
	header := -1
	for i, line := range lines {
		if strings.HasPrefix(line, "Name") && strings.Contains(line, "Id") && strings.Contains(line, "Version") {
			header = i
			break
		}
	}
	if header < 0 {
		return nil
	}
	idColumn := strings.Index(lines[header], "Id")
	versionColumn := strings.Index(lines[header], "Version")
	if idColumn < 0 || versionColumn <= idColumn {
		return nil
	}
	var entries []listEntry
	for _, line := range lines[header+1:] {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "---") || len(line) <= versionColumn {
			continue
		}
		name := strings.TrimSpace(line[idColumn:versionColumn])
		if name == "" {
			continue
		}
		entry := listEntry{name: name}
		if fields := strings.Fields(line[versionColumn:]); len(fields) > 0 {
			entry.version = fields[0]
		}
		entries = append(entries, entry)
	}
	return entries
}

// ---------- detecting and choosing managers ----------

func managerNames() []string {
	names := make([]string, 0, len(backends))
	for _, b := range backends {
		names = append(names, b.name)
	}
	return names
}

// localManagerNames are the managers that make sense on this operating system.
func localManagerNames() []string {
	var names []string
	for _, b := range backends {
		if len(b.oses) == 0 || slices.Contains(b.oses, runtime.GOOS) {
			names = append(names, b.name)
		}
	}
	return names
}

// findBackend finds a manager by its name or by its program (for example xbps-install).
func findBackend(name string) (backend, bool) {
	for _, b := range backends {
		if b.name == name || b.binary() == name {
			return b, true
		}
	}
	return backend{}, false
}

// detectInstalled returns the managers found on this computer, in the order of use.
func detectInstalled() []backend {
	var installed []backend
	for _, b := range backends {
		if len(b.oses) > 0 && !slices.Contains(b.oses, runtime.GOOS) {
			continue
		}
		if _, err := exec.LookPath(b.binary()); err == nil {
			installed = append(installed, b)
		}
	}
	return installed
}

func hasBackend(installed []backend, name string) bool {
	for _, b := range installed {
		if b.name == name {
			return true
		}
	}
	return false
}

// coveredBy returns the name of the manager (among the active ones) that already does
// the work of b for this action, or "". For example paru covers pacman, and paru covers yay.
func coveredBy(b backend, active []backend, action string) string {
	for _, other := range active {
		if other.name != b.name && supports(other, action) && slices.Contains(other.covers, b.name) {
			return other.name
		}
	}
	return ""
}

// supports tells whether a manager can do an action.
func supports(b backend, action string) bool {
	return b.actions[action] != nil
}

// ---------- building and running commands ----------

// readOnly actions never need sudo.
func readOnly(action string) bool {
	return action == "info" || action == "list" || action == "search"
}

// buildCommands builds the commands of an action: the package name goes where "{pkg}" is
// (or at the end of the last command), and sudo goes in front when it is needed.
func buildCommands(b backend, action, target string) [][]string {
	var result [][]string
	placed := false
	for _, template := range b.actions[action] {
		command := make([]string, 0, len(template)+2)
		for _, arg := range template {
			if arg == "{pkg}" {
				command = append(command, target)
				placed = true
			} else {
				command = append(command, arg)
			}
		}
		result = append(result, command)
	}
	if target != "" && !placed && len(result) > 0 {
		last := len(result) - 1
		result[last] = append(result[last], target)
	}
	if b.sudo && !readOnly(action) {
		for i, command := range result {
			result[i] = append([]string{"sudo"}, command...)
		}
	}
	return result
}

// runCommand runs a command showing its output and letting the user answer its questions.
func runCommand(command []string) error {
	fmt.Println("Running:", strings.Join(command, " "))
	c := exec.Command(command[0], command[1:]...)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}

// runAction runs all the commands of an action, one after the other, and stops at the first error.
func runAction(b backend, action, target string) error {
	if !supports(b, action) {
		return fmt.Errorf("%s does not support %q", b.name, action)
	}
	for _, command := range buildCommands(b, action, target) {
		if err := runCommand(command); err != nil {
			return err
		}
	}
	return nil
}

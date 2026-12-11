package main

import (
	_ "embed"
	"fmt"
	"os"
	"slices"
	"strings"
)

//go:embed help.md
var helpText string

// aliases maps every name the user can type to the Orb command it stands for.
// The extra aliases always work, even when the managers they come from are not installed.
var aliases = map[string]string{
	"install":      "install",
	"add":          "install",
	"-S":           "install",
	"in":           "install", // zypper
	"-i":           "install", // xbps
	"remove":       "remove",
	"uninstall":    "remove",
	"-R":           "remove",
	"rm":           "remove", // zypper
	"del":          "remove", // apk
	"erase":        "remove", // dnf
	"removedeps":   "removedeps",
	"-Rs":          "removedeps",
	"update":       "update",
	"refresh":      "update",
	"-Sy":          "update",
	"ref":          "update", // zypper
	"updateall":    "updateall",
	"upgrade":      "updateall",
	"-Syu":         "updateall",
	"-Suy":         "updateall", // accepted silently, it is not shown in the help
	"dup":          "updateall", // zypper
	"full-upgrade": "updateall", // apt
	"search":       "search",
	"-Ss":          "search", // pacman
	"se":           "search", // zypper
	"list":         "list",
	"ls":           "list", // flatpak, winget
	"-Q":           "list", // pacman
	"info":         "info",
	"show":         "info", // apt
	"-Si":          "info", // pacman
	"if":           "info", // zypper
	"help":         "help",
	"-h":           "help",
	"--help":       "help",
}

type options struct {
	command string   // the word the user typed, before resolving aliases
	name    string   // the package name
	from    string   // --from
	only    []string // --only
	skip    []string // --skip
	yes     bool     // -y
}

// allows tells whether --only and --skip let a manager through.
func (o options) allows(name string) bool {
	if len(o.only) > 0 && !slices.Contains(o.only, name) {
		return false
	}
	return !slices.Contains(o.skip, name)
}

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}
	// "run" passes everything after it untouched, so it is handled before reading the options.
	if os.Args[1] == "run" {
		runPassthrough(os.Args[2:])
		return
	}

	opts := parseArgs(os.Args[1:])
	if opts.command == "" {
		printHelp()
		return
	}
	command, known := aliases[opts.command]
	if !known {
		unknownCommand(opts.command)
		return
	}
	if command == "help" {
		printHelp()
		return
	}
	checkManagerNames(opts)

	installed := detectInstalled()
	if len(installed) == 0 {
		fail("No supported package manager found (looked for: %s)", strings.Join(localManagerNames(), ", "))
	}

	switch command {
	case "install", "remove", "removedeps":
		needName(opts)
		b, target, ok := resolve(installed, opts, command)
		if !ok {
			os.Exit(1)
		}
		if !confirm("Continue?", opts.yes) {
			return
		}
		finish(runAction(b, command, target))

	case "update":
		if opts.name != "" {
			// "-Sy <package>" refreshes the list and then updates one package: a recipe for partial upgrades.
			if opts.command == "-Sy" {
				warnPartialUpgrade()
				if confirm("Update the whole system instead?", opts.yes) {
					updateAll(installed, opts)
					return
				}
			}
			b, target, ok := resolve(installed, opts, "update")
			if !ok {
				os.Exit(1)
			}
			if !confirm("Continue?", opts.yes) {
				return
			}
			finish(runAction(b, "update", target))
			return
		}
		// Without a name: warn, and offer the safe choice (update everything) first.
		warnPartialUpgrade()
		if confirm("Update the whole system instead?", opts.yes) {
			updateAll(installed, opts)
			return
		}
		refreshLists(installed, opts)

	case "updateall":
		updateAll(installed, opts)

	case "search":
		needName(opts)
		searchAll(selected(installed, opts, "search"), opts.name)

	case "info":
		needName(opts)
		b, target, ok := resolve(installed, opts, "info")
		if !ok {
			os.Exit(1)
		}
		finish(runAction(b, "info", target))

	case "list":
		listAll(selected(installed, opts, "list"))
	}
}

func printHelp() {
	if renderMarkdown(helpText) {
		return
	}
	fmt.Print(helpText)
}

func needName(opts options) {
	if opts.name == "" {
		fail("Specify a package name")
	}
}

// finish exits with an error message when a command failed.
func finish(err error) {
	if err != nil {
		fail("Error: %v", err)
	}
}

// ---------- reading the command line ----------

// parseArgs separates the options from the words of the command.
func parseArgs(args []string) options {
	var opts options
	var words []string
	for i := 0; i < len(args); i++ {
		if args[i] == "-y" || args[i] == "--yes" {
			opts.yes = true
			continue
		}
		if value, ok := flagValue(args, &i, "--from"); ok {
			opts.from = value
			continue
		}
		if value, ok := flagValue(args, &i, "--only"); ok {
			opts.only = splitList(value)
			continue
		}
		if value, ok := flagValue(args, &i, "--skip"); ok {
			opts.skip = splitList(value)
			continue
		}
		words = append(words, args[i])
	}
	if len(words) > 0 {
		opts.command = words[0]
	}
	if len(words) > 1 {
		opts.name = words[1]
	}
	return opts
}

// flagValue reads "--flag value" or "--flag=value". It moves i when it uses the next word.
func flagValue(args []string, i *int, flag string) (string, bool) {
	if args[*i] == flag {
		if *i+1 >= len(args) {
			fail("%s needs a value", flag)
		}
		*i++
		return args[*i], true
	}
	if strings.HasPrefix(args[*i], flag+"=") {
		return strings.TrimPrefix(args[*i], flag+"="), true
	}
	return "", false
}

func splitList(value string) []string {
	var result []string
	for _, item := range strings.Split(value, ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			result = append(result, item)
		}
	}
	return result
}

// checkManagerNames refuses names of managers that Orb does not know.
func checkManagerNames(opts options) {
	var all []string
	if opts.from != "" {
		all = append(all, opts.from)
	}
	all = append(all, opts.only...)
	all = append(all, opts.skip...)
	known := managerNames()
	for _, name := range all {
		if !slices.Contains(known, name) {
			fail("Unknown manager: %s (supported: %s)", name, strings.Join(known, ", "))
		}
	}
}

// ---------- unknown commands ----------

// unknownCommand reports a command that does not exist and suggests the most similar one.
func unknownCommand(word string) {
	fmt.Fprintf(os.Stderr, "Unknown command: %s\n", word)

	keys := make([]string, 0, len(aliases))
	for key := range aliases {
		keys = append(keys, key)
	}
	slices.Sort(keys)

	best, bestDistance := "", 3
	for _, key := range keys {
		if strings.HasPrefix(key, "-") {
			continue
		}
		if d := distance(word, key); d < bestDistance {
			best, bestDistance = key, d
		}
	}
	if best != "" {
		fmt.Fprintf(os.Stderr, "Did you mean %q?\n", best)
	}
	fmt.Fprintln(os.Stderr, "Run 'orb help' to see all the commands.")
	os.Exit(1)
}

// distance is the Levenshtein distance: how many single-letter edits turn a into b.
func distance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	previous := make([]int, len(rb)+1)
	for j := range previous {
		previous[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		current := make([]int, len(rb)+1)
		current[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			current[j] = smallest(previous[j]+1, current[j-1]+1, previous[j-1]+cost)
		}
		previous = current
	}
	return previous[len(rb)]
}

func smallest(a, b, c int) int {
	result := a
	if b < result {
		result = b
	}
	if c < result {
		result = c
	}
	return result
}

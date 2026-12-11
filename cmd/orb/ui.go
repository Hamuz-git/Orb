package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

//go:embed help-style.json
var helpStyle string

// isTerminal tells whether f is connected to a terminal (and not to a pipe or a file).
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// interactive tells whether a person can press a key.
func interactive() bool {
	return isTerminal(os.Stdin)
}

// markdownViewers are the terminal renderers tried, in order, for the help page.
var markdownViewers = []struct {
	name string
	args []string
}{
	{"glow", []string{"-"}},
	{"mdcat", []string{"-"}},
	{"bat", []string{"--language=markdown", "--style=plain", "--paging=never", "-"}},
	{"batcat", []string{"--language=markdown", "--style=plain", "--paging=never", "-"}},
}

// pager returns the full-screen pager to use, if one is installed.
func pager() (path string, name string) {
	for _, name := range []string{"less", "more"} {
		if path, err := exec.LookPath(name); err == nil {
			return path, name
		}
	}
	return "", ""
}

// terminalWidth returns the number of columns of the terminal, or 0.
func terminalWidth() int {
	if !isTerminal(os.Stdin) {
		return 0
	}
	cmd := exec.Command("stty", "size")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(out))
	if len(fields) != 2 {
		return 0
	}
	width, err := strconv.Atoi(fields[1])
	if err != nil || width < 20 {
		return 0
	}
	return width
}

// glowArgs builds glow's arguments for the current terminal.
func glowArgs(paged bool, width int, stylePath string) []string {
	args := []string{}
	if paged {
		args = append(args, "-p")
	}
	if width > 0 {
		args = append(args, "-w", strconv.Itoa(width))
	}
	if stylePath != "" {
		args = append(args, "-s", stylePath)
	}
	return append(args, "-")
}

// helpStyleFile writes the embedded glow style to a temporary file. It returns
// an empty path when the file cannot be created, so glow uses its own style.
func helpStyleFile(width int) (string, func()) {
	if helpStyle == "" {
		return "", func() {}
	}
	style := helpStyle
	// List markers ("1. ") get a hanging indent, so the text is wrapped a
	// little narrower than the terminal; the rule and margins follow suit.
	const listIndent = 4
	avail := 76
	margin := 2
	if width > 0 {
		avail = 100
		if avail > width-listIndent-4 {
			avail = width - listIndent - 4
		}
		if avail < 20 {
			avail = 20
		}
		margin = (width - avail) / 2
		if margin < 2 {
			margin = 2
		}
	}
	rule := "\\u001b[2m" + strings.Repeat("─", avail) + "\\u001b[0m"
	style = strings.ReplaceAll(style, "{{rule}}", rule)
	style = strings.ReplaceAll(style, "{{margin}}", strconv.Itoa(margin))

	f, err := os.CreateTemp("", "orb-help-style-*.json")
	if err != nil {
		return "", func() {}
	}
	_, err = f.WriteString(style)
	f.Close()
	if err != nil {
		os.Remove(f.Name())
		return "", func() {}
	}
	return f.Name(), func() { os.Remove(f.Name()) }
}

// renderMarkdown shows text through the first available viewer. It returns false
// when stdout is not a terminal or no viewer works, so the caller can print it raw.
func renderMarkdown(text string) bool {
	if !isTerminal(os.Stdout) {
		return false
	}
	pagerPath, pagerName := pager()
	width := terminalWidth()
	stylePath, cleanup := helpStyleFile(width)
	defer cleanup()
	for _, viewer := range markdownViewers {
		path, err := exec.LookPath(viewer.name)
		if err != nil {
			continue
		}
		// glow is rendered in memory first: the output is polished (list
		// indentation, table headers) and then shown full screen by the pager.
		if viewer.name == "glow" {
			rendered, ok := renderGlow(path, glowArgs(false, width, stylePath), text)
			if !ok {
				continue
			}
			rendered = polishMarkdown(rendered)
			if pagerPath != "" && pageText(pagerPath, pagerName, rendered) {
				return true
			}
			fmt.Fprint(os.Stdout, rendered)
			return true
		}
		if runViewer(path, viewer.args, text) {
			return true
		}
	}
	return false
}

// renderGlow runs glow and returns its output.
func renderGlow(path string, args []string, text string) (string, bool) {
	cmd := exec.Command(path, args...)
	cmd.Stdin = strings.NewReader(text)
	out, err := cmd.Output()
	if err != nil {
		return "", false
	}
	return string(out), true
}

var (
	ansiRE     = regexp.MustCompile("\x1b\\[[0-9;?]*[A-Za-z]")
	listMarker = regexp.MustCompile(`^(\s*)(\d+\.|[-*+•])\s+`)
)

// stripANSI removes the color escapes from a line.
func stripANSI(line string) string {
	return ansiRE.ReplaceAllString(line, "")
}

// polishMarkdown makes glow's output closer to a Markdown preview: wrapped
// lines of a list are indented under the item text, and table headers are bold.
func polishMarkdown(out string) string {
	lines := strings.Split(out, "\n")
	listCol := 0
	for i, line := range lines {
		plain := stripANSI(line)
		if strings.TrimSpace(plain) == "" {
			listCol = 0
			continue
		}
		if m := listMarker.FindStringSubmatch(plain); m != nil {
			listCol = utf8.RuneCountInString(m[1]) + utf8.RuneCountInString(m[2]) + 1
			continue
		}
		if listCol > 0 && !strings.Contains(plain, "│") {
			lead := len(plain) - len(strings.TrimLeft(plain, " "))
			if lead < listCol {
				body := strings.TrimLeft(strings.TrimRight(line, " \t"), " ")
				lines[i] = strings.Repeat(" ", listCol) + body
			}
			continue
		}
		if i+1 < len(lines) && strings.Contains(plain, "│") &&
			strings.Contains(stripANSI(lines[i+1]), "┼") {
			lines[i] = "\x1b[1m" + line + "\x1b[0m"
		}
	}
	return strings.Join(boxTables(lines), "\n")
}

// isTableLine tells whether a rendered line belongs to a table.
func isTableLine(line string) bool {
	plain := stripANSI(line)
	return strings.Contains(plain, "│") || strings.Contains(plain, "┼")
}

// boxTables adds the outer frame and the row rules that glow does not draw.
func boxTables(lines []string) []string {
	out := make([]string, 0, len(lines)+8)
	for i := 0; i < len(lines); {
		if !isTableLine(lines[i]) {
			out = append(out, lines[i])
			i++
			continue
		}
		j := i
		for j < len(lines) && strings.TrimSpace(stripANSI(lines[j])) != "" && isTableLine(lines[j]) {
			j++
		}
		block := lines[i:j]
		sep := -1
		for k, line := range block {
			if strings.Contains(stripANSI(line), "┼") {
				sep = k
				break
			}
		}
		if sep < 0 {
			out = append(out, block...)
			i = j
			continue
		}
		sepPlain := []rune(stripANSI(block[sep]))
		left := 0
		for left < len(sepPlain) && sepPlain[left] == ' ' {
			left++
		}
		last := len(sepPlain) - 1
		for last > left && sepPlain[last] == ' ' {
			last--
		}
		if last <= left {
			out = append(out, block...)
			i = j
			continue
		}
		right := last
		border := func(first, cross, end rune) string {
			runes := append([]rune{first}, sepPlain[left:right+1]...)
			for k, r := range runes {
				if r == '┼' {
					runes[k] = cross
				}
			}
			return strings.Repeat(" ", left-1) + string(runes) + string(end)
		}
		firstBar := left
		for firstBar < len(sepPlain) && sepPlain[firstBar] != '┼' {
			firstBar++
		}
		startsRow := func(line string) bool {
			p := []rune(stripANSI(line))
			if firstBar >= len(p) || firstBar <= left {
				return false
			}
			return strings.TrimSpace(string(p[left:firstBar])) != ""
		}
		frame := func(line string) string {
			return replaceVisible(line, map[int]rune{left - 1: '│'}) + "│"
		}
		out = append(out, border('┌', '┬', '┐'))
		for k, line := range block {
			if k == sep {
				out = append(out, border('├', '┼', '┤'))
				continue
			}
			if k > sep+1 && isTableLine(line) && startsRow(line) {
				out = append(out, border('├', '┼', '┤'))
			}
			out = append(out, frame(line))
		}
		out = append(out, border('└', '┴', '┘'))
		i = j
	}
	return out
}

// replaceVisible replaces visible runes (ANSI escapes do not count) at the
// given columns of a rendered line.
func replaceVisible(line string, repl map[int]rune) string {
	var b strings.Builder
	visible := 0
	for i := 0; i < len(line); {
		if loc := ansiRE.FindStringIndex(line[i:]); loc != nil && loc[0] == 0 {
			b.WriteString(line[i : i+loc[1]])
			i += loc[1]
			continue
		}
		r, size := utf8.DecodeRuneInString(line[i:])
		if ch, ok := repl[visible]; ok {
			b.WriteRune(ch)
		} else {
			b.WriteRune(r)
		}
		visible++
		i += size
	}
	return b.String()
}

// pageText shows rendered text in the pager, full screen.
func pageText(path, name, content string) bool {
	args := []string{}
	if name == "less" {
		args = append(args, "-R")
	}
	cmd := exec.Command(path, args...)
	cmd.Stdin = strings.NewReader(content)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), "LESS=-R", "LESSCHARSET=utf-8")
	return cmd.Run() == nil
}

// runViewer runs one viewer with text on its stdin.
func runViewer(path string, args []string, text string, extraEnv ...string) bool {
	cmd := exec.Command(path, args...)
	cmd.Stdin = strings.NewReader(text)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if len(extraEnv) > 0 {
		cmd.Env = append(os.Environ(), extraEnv...)
	}
	return cmd.Run() == nil
}

// fail prints an error message on stderr and exits with status 1.
func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

// confirm asks a [Y/n] question. Enter means yes.
func confirm(question string, yes bool) bool {
	if yes {
		return true
	}
	if !interactive() {
		fail("Not an interactive terminal: use -y to confirm")
	}
	fmt.Print(question + " [Y/n] ")
	var answer string
	fmt.Scanln(&answer)
	answer = strings.ToLower(answer)
	// "s" and "si" are accepted too, for people used to Italian prompts.
	return answer == "" || answer == "y" || answer == "yes" || answer == "s" || answer == "si"
}

// menu shows numbered rows and returns the index of the chosen one, or -1.
func menu(title string, rows []string) int {
	fmt.Println(title)
	for i, row := range rows {
		fmt.Printf("  %d) %s\n", i+1, row)
	}
	fmt.Printf("Choose [1-%d]: ", len(rows))
	var choice int
	fmt.Scanln(&choice)
	if choice < 1 || choice > len(rows) {
		return -1
	}
	return choice - 1
}

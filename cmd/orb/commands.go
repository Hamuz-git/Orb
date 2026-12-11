package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
)

// ---------- choosing the managers to use ----------

// candidates returns the managers to consider for an action: the ones allowed by
// --only and --skip, able to do the action, and not covered by another active manager.
func candidates(installed []backend, opts options, action string) []backend {
	var active []backend
	for _, b := range installed {
		if opts.allows(b.name) {
			active = append(active, b)
		}
	}
	var result []backend
	for _, b := range active {
		if supports(b, action) && coveredBy(b, active, action) == "" {
			result = append(result, b)
		}
	}
	return result
}

// selected is like candidates, but --from picks one manager directly.
func selected(installed []backend, opts options, action string) []backend {
	if opts.from != "" {
		for _, b := range installed {
			if b.name == opts.from && supports(b, action) {
				return []backend{b}
			}
		}
		fail("Manager not available, or it does not support %q: %s", action, opts.from)
	}
	return candidates(installed, opts, action)
}

type lookupResult struct {
	mgr    backend
	info   pkgInfo
	status lookupStatus
}

// lookup asks a manager about a package: available (install, info) or installed (the rest).
func lookup(b backend, action, name string) (pkgInfo, lookupStatus) {
	query := b.available
	switch action {
	case "remove", "removedeps", "update":
		query = b.installed
	case "info":
		if b.infoInstalledOnly {
			query = b.installed
		}
	}
	if query == nil {
		// This manager has no way to be asked: assume the package may be there.
		return pkgInfo{target: name}, statusFound
	}
	return query(name)
}

// lookupAll asks all the managers at the same time. A manager that does not answer
// in time is marked as timed out and does not block the others.
func lookupAll(list []backend, action, name string) []lookupResult {
	results := make([]lookupResult, len(list))
	var wg sync.WaitGroup
	for i, b := range list {
		wg.Add(1)
		go func(i int, b backend) {
			defer wg.Done()
			info, status := lookup(b, action, name)
			results[i] = lookupResult{mgr: b, info: info, status: status}
		}(i, b)
	}
	wg.Wait()
	return results
}

func describe(r lookupResult) string {
	return fmt.Sprintf("%-8s %-14s %s", r.mgr.name, r.info.version, r.info.origin)
}

// resolve decides which manager (and which package name) to use.
// With --from the manager is chosen directly. Otherwise Orb asks all the managers
// and shows a menu when more than one has the package.
func resolve(installed []backend, opts options, action string) (backend, string, bool) {
	if opts.from != "" {
		for _, b := range installed {
			if b.name == opts.from {
				if !supports(b, action) {
					fmt.Fprintf(os.Stderr, "%s does not support %q\n", b.name, action)
					return backend{}, "", false
				}
				return b, opts.name, true
			}
		}
		fmt.Fprintf(os.Stderr, "Manager not available: %s\n", opts.from)
		return backend{}, "", false
	}

	list := candidates(installed, opts, action)
	if len(list) == 0 {
		fmt.Fprintf(os.Stderr, "No installed manager supports %q\n", action)
		return backend{}, "", false
	}

	var found []lookupResult
	var silent []string
	for _, r := range lookupAll(list, action, opts.name) {
		switch r.status {
		case statusFound:
			found = append(found, r)
		case statusTimeout:
			silent = append(silent, r.mgr.name)
		}
	}

	if len(found) == 0 {
		if action == "install" || action == "info" {
			fmt.Fprintf(os.Stderr, "%q was not found in any manager\n", opts.name)
		} else {
			fmt.Fprintf(os.Stderr, "%q is not installed with any manager\n", opts.name)
		}
		if len(silent) > 0 {
			fmt.Fprintln(os.Stderr, "No answer from:", strings.Join(silent, ", "))
		}
		return backend{}, "", false
	}
	if len(found) == 1 {
		return found[0].mgr, found[0].info.target, true
	}

	var rows []string
	for _, r := range found {
		rows = append(rows, describe(r))
	}
	if !interactive() {
		fmt.Fprintln(os.Stderr, "Several managers match:")
		for _, row := range rows {
			fmt.Fprintln(os.Stderr, "  "+row)
		}
		fmt.Fprintln(os.Stderr, "Use --from <manager> to choose one.")
		return backend{}, "", false
	}
	choice := menu("Several managers match:", rows)
	if choice < 0 {
		fmt.Fprintln(os.Stderr, "No manager chosen")
		return backend{}, "", false
	}
	return found[choice].mgr, found[choice].info.target, true
}

// ---------- update ----------

func warnPartialUpgrade() {
	fmt.Println("Refreshing only the package list can cause partial upgrades and break packages.")
}

// refreshLists refreshes the package lists only, without upgrading anything.
func refreshLists(installed []backend, opts options) {
	for _, b := range candidates(installed, opts, "refresh") {
		fmt.Println("==", b.name, "==")
		if err := runAction(b, "refresh", ""); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
		}
	}
}

// updateAll updates every detected manager, one after the other, and prints a summary.
func updateAll(installed []backend, opts options) {
	if opts.from != "" {
		if !hasBackend(installed, opts.from) {
			fail("Manager not available: %s", opts.from)
		}
		opts.only = []string{opts.from}
	}

	skipped := map[string]string{}
	var active []backend
	for _, b := range installed {
		if opts.allows(b.name) {
			active = append(active, b)
		} else {
			skipped[b.name] = "skipped (--only/--skip)"
		}
	}

	var toRun []backend
	var names []string
	for _, b := range active {
		if helper := coveredBy(b, active, "updateall"); helper != "" {
			skipped[b.name] = "covered by " + helper
		} else if !supports(b, "updateall") {
			skipped[b.name] = "not supported"
		} else {
			toRun = append(toRun, b)
			names = append(names, b.name)
		}
	}

	if len(toRun) == 0 {
		fail("Nothing to update")
	}
	fmt.Println("Orb will update:", strings.Join(names, ", "))
	if !confirm("Continue?", opts.yes) {
		return
	}

	// The sudo password is asked once, at the start, and not in the middle of the process.
	for _, b := range toRun {
		if b.sudo {
			if err := runCommand([]string{"sudo", "-v"}); err != nil {
				fail("sudo failed: %v", err)
			}
			break
		}
	}

	var summary []string
	failed := false
	systemFailed := ""
	for _, b := range installed {
		if reason, ok := skipped[b.name]; ok {
			summary = append(summary, b.name+": "+reason)
			continue
		}
		// Helpers build against the system libraries: if the system update failed, skip them.
		if b.kind == kindHelper && systemFailed != "" {
			summary = append(summary, b.name+": skipped ("+systemFailed+" failed)")
			continue
		}
		fmt.Println("==", b.name, "==")
		if err := runAction(b, "updateall", ""); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			summary = append(summary, b.name+": failed")
			failed = true
			if b.kind == kindSystem {
				systemFailed = b.name
			}
			continue
		}
		summary = append(summary, b.name+": ok")
	}

	fmt.Println()
	fmt.Println("Summary:")
	for _, line := range summary {
		fmt.Println(" ", line)
	}
	if failed {
		os.Exit(1)
	}
}

// ---------- search ----------

type searchResult struct {
	mgr    backend
	output string
	note   string
}

// searchAll searches in all the managers at the same time, with a time limit.
func searchAll(list []backend, name string) {
	results := make([]searchResult, len(list))
	var wg sync.WaitGroup
	for i, b := range list {
		wg.Add(1)
		go func(i int, b backend) {
			defer wg.Done()
			out, err := captureAction(searchTimeout, b, "search", name)
			res := searchResult{mgr: b, output: strings.TrimSpace(out)}
			switch {
			case err == errTimeout:
				res.note = "no answer (timed out)"
			case err != nil && res.output == "":
				var exitErr *exec.ExitError
				if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
					res.note = "no results"
				} else {
					res.note = "error: " + err.Error()
				}
			case res.output == "" || strings.Contains(res.output, "No matches found"):
				res.note = "no results"
			}
			results[i] = res
		}(i, b)
	}
	wg.Wait()

	for _, r := range results {
		fmt.Println("==", r.mgr.name, "==")
		if r.note != "" {
			fmt.Println(r.note)
		} else {
			fmt.Println(r.output)
		}
		fmt.Println()
	}
}

// ---------- list ----------

type listRow struct {
	name    string
	version string
	manager string
}

// listAll prints one single list of the installed packages, sorted by name,
// with the manager next to each one, so every line makes sense even with grep.
func listAll(list []backend) {
	var rows []listRow
	for _, b := range list {
		if b.parseList == nil {
			fmt.Fprintf(os.Stderr, "%s: listing is not supported\n", b.name)
			continue
		}
		out, err := captureAction(listTimeout, b, "list", "")
		if err != nil && out == "" {
			fmt.Fprintf(os.Stderr, "%s: could not list the packages (%v)\n", b.name, err)
			continue
		}
		for _, entry := range b.parseList(out) {
			rows = append(rows, listRow{name: entry.name, version: entry.version, manager: b.name})
		}
	}

	slices.SortStableFunc(rows, func(a, b listRow) int {
		return strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
	})

	// The same name installed with more than one manager gets a note on every line.
	managersOf := map[string][]string{}
	for _, r := range rows {
		managersOf[r.name] = append(managersOf[r.name], r.manager)
	}

	nameWidth, versionWidth := 0, 0
	for _, r := range rows {
		if len(r.name) > nameWidth {
			nameWidth = len(r.name)
		}
		if len(r.version) > versionWidth {
			versionWidth = len(r.version)
		}
	}

	pretty := isTerminal(os.Stdout)
	for _, r := range rows {
		note := ""
		for _, other := range managersOf[r.name] {
			if other != r.manager {
				note += " (also in " + other + ")"
			}
		}
		if pretty {
			fmt.Printf("%-*s  %-*s  %s%s\n", nameWidth, r.name, versionWidth, r.version, r.manager, note)
		} else {
			fmt.Printf("%s\t%s\t%s%s\n", r.name, r.version, r.manager, note)
		}
	}
}

// ---------- run ----------

// runPassthrough passes a command straight to a manager, with the sudo rule of that manager.
func runPassthrough(args []string) {
	if len(args) == 0 {
		fail("Usage: orb run <manager> <arguments>")
	}
	b, ok := findBackend(args[0])
	if !ok {
		fail("Unknown manager: %s (supported: %s)", args[0], strings.Join(managerNames(), ", "))
	}
	command := append([]string{}, args...)
	if b.sudo {
		command = append([]string{"sudo"}, command...)
	}
	finish(runCommand(command))
}

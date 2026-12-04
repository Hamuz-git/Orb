package main

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
)

func main() {
	err := runAction("paru", "list", "")
	fmt.Println(err)
	pkgManagers := []string{"pacman", "paru", "yay", "flatpak"}
	installed := findPkgManager(pkgManagers)
	fmt.Println(chooseManager(installed))

	fmt.Println(installed)
	if len(os.Args) < 2 {
		fmt.Println("help")
		return

	}
	switch os.Args[1] {
	default:
		fmt.Println("Comando sconosciuto")
	case "install", "add", "-S":
		if packageNameMissing() {
			fmt.Println("Specifica il nome del pacchetto")
			return
		}
		if !askConfirm() {
			return
		}
		install(os.Args[2])
	case "remove", "-R", "uninstall":
		if packageNameMissing() {
			fmt.Println("Specifica il nome del pacchetto")
			return
		}
		if !askConfirm() {
			return
		}
		remove(os.Args[2])
	case "removedeps", "-Rs":
		if packageNameMissing() {
			fmt.Println("Specifica il nome del pacchetto")
			return
		}
		if !askConfirm() {
			return
		}
		removedeps(os.Args[2])
	case "update", "-Sy", "refresh":
		if !askConfirm() {
			return
		}
		if packageNameMissing() {
			fmt.Println("Vuoi aggiornare l'elenco dei pacchetti?")
			return
		}
		update(os.Args[2])
	case "updateall", "-Syu", "upgrade":
		if !askConfirm() {
			return
		}
		var summary []string
		for _, pkgManager := range installed {
			if pkgManager == "pacman" && aurhpp(installed) {
				summary = append(summary, pkgManager+":covered by AUR helper")
				continue
			}
			if pkgManager != "flatpak" {
				fmt.Println("Skipping", (pkgManager))
				summary = append(summary, pkgManager+":skipped (test)")
				continue
			}
			err := excmd(pkgManager, upargument(pkgManager))
			if err != nil {
				fmt.Println("errore:", err)
				summary = append(summary, pkgManager+":failed")
			} else {
				summary = append(summary, pkgManager+":ok")
			}
		}
		for _, line := range summary {
			fmt.Println(line)
		}
	case "search":
		if packageNameMissing() {
			fmt.Println("Specifica il nome del pacchetto")
			return
		}
		for _, pkgManager := range installed {
			if pkgManager == "pacman" && aurhpp(installed) {
				continue
			}
			search(pkgManager, os.Args[2])
		}
	case "info":
		if packageNameMissing() {
			fmt.Println("Specifica il nome del pacchetto")
			return
		}
		info(os.Args[2])
	case "list":
		fmt.Println("Vuoi vedere la lista  dei pacchetti installati")

	}
}

func packageNameMissing() bool {
	return len(os.Args) < 3
}

func install(name string) {
	fmt.Println("Vuoi installare", name)
}
func remove(name string) {
	fmt.Println("vuoi disinstallare", name)
}
func search(manager, name string) {
	fmt.Println("==", manager, "==")
	srFlag := "-Ss"
	if manager == "flatpak" {
		srFlag = "search"
	}
	out, err := exec.Command(manager, srFlag, name).Output()
	if err != nil {
		fmt.Println("errore:", err)
		return
	}
	fmt.Println(string(out))
}
func info(name string) {
	fmt.Println("Vuoi vedere le informazioni di", name)
}
func removedeps(name string) {
	fmt.Println("Vuoi disinstallare", name, "e le sue dipendenze")
}
func update(name string) {
	fmt.Println("Vuoi aggiornare", name)
}
func detect(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
func findPkgManager(pkgManagers []string) []string {
	var installed []string
	for _, pkgManager := range pkgManagers {
		if detect(pkgManager) {
			installed = append(installed, pkgManager)
		}
	}
	return installed
}
func aurhpp(installed []string) bool {
	return slices.Contains(installed, "paru") || slices.Contains(installed, "yay")
}
func askConfirm() bool {
	var sn string
	fmt.Print("Vuoi continuare? [S/n] ")
	fmt.Scanln(&sn)
	return sn == "s" || sn == "S" || sn == ""
}
func upargument(pkgManager string) []string {
	switch pkgManager {
	case "pacman", "paru", "yay":
		return []string{"-Syu", "--noconfirm"}
	case "flatpak":
		return []string{"update", "-y"}
	default:
		return nil
	}
}
func excmd(pkgManager string, argument []string) error {
	cmd := exec.Command(pkgManager, argument...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
func flagsFor(manager, action string) []string {
	if manager == "flatpak" {
		switch action {
		case "install":
			return []string{"install", "-y"}
		case "remove":
			return []string{"uninstall", "-y"}
		case "info":
			return []string{"info"}
		case "list":
			return []string{"list"}
		default:
			return nil
		}
	}
	switch action {
	case "install":
		return []string{"-S", "--noconfirm"}
	case "remove":
		return []string{"-R", "--noconfirm"}
	case "removedeps":
		return []string{"-Rs", "--noconfirm"}
	case "info":
		return []string{"-Si"}
	case "list":
		return []string{"-Q"}
	default:
		return nil
	}
}
func buildCmd(manager, action, name string) []string {
	cmd := append([]string{manager}, flagsFor(manager, action)...)
	if name != "" {
		cmd = append(cmd, name)
	}
	if manager == "pacman" {
		cmd = append([]string{"sudo"}, cmd...)
	}
	return cmd
}
func runAction(manager, action, name string) error {
	cmd := buildCmd(manager, action, name)
	return excmd(cmd[0], cmd[1:])
}
func chooseManager(installed []string) string {
	var choices []string
	for _, pkgManager := range installed {
		if pkgManager == "pacman" && aurhpp(installed) {
			continue
		}
		choices = append(choices, pkgManager)
	}
	if len(choices) == 0 {
		return ""
	}
	if len(choices) == 1 {
		return choices[0]
	}
	for i, pkgManager := range choices {
		fmt.Println(i+1, pkgManager)
	}
	var choice int
	fmt.Print("Scegli: ")
	fmt.Scanln(&choice)
	if choice < 1 || choice > len(choices) {
		return ""
	}
	return choices[choice-1]
}

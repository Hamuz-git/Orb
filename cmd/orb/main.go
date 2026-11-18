package main

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
)

func main() {
	pkgManagers := []string{"pacman", "paru", "yay", "flatpak"}
	installed := findPkgManager(pkgManagers)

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
				continue
			}
			if pkgManager != "flatpak" {
				fmt.Println("Skipping", (pkgManager))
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

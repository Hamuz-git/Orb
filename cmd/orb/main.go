package main

import (
	"fmt"
	"os"
	"os/exec"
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
		install(os.Args[2])
	case "remove", "-R", "uninstall":
		if packageNameMissing() {
			fmt.Println("Specifica il nome del pacchetto")
			return
		}
		remove(os.Args[2])
	case "removedeps", "-Rs":
		if packageNameMissing() {
			fmt.Println("Specifica il nome del pacchetto")
			return
		}
		removedeps(os.Args[2])
	case "update", "-Sy", "refresh":
		if packageNameMissing() {
			fmt.Println("Vuoi aggiornare l'elenco dei pacchetti?")
			return
		}
		update(os.Args[2])
	case "updateall", "-Syu", "upgrade":
		fmt.Println("Vuoi aggiornare tutti i pacchetti?")
	case "search":
		if packageNameMissing() {
			fmt.Println("Specifica il nome del pacchetto")
			return
		}
		search("pacman", os.Args[2])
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
func remove(manager, name string) {
	fmt.Println("vuoi disinstallare", name)
}
func search(name string) {
	out, err := exec.Command("manager", "-Ss", name).Output()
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

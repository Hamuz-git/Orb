package main

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
)

// Gestori che Orb conosce, nell'ordine in cui vengono usati:
// prima quelli di sistema, poi gli helper AUR, poi quelli a livello utente.
var knownManagers = []string{"pacman", "paru", "yay", "flatpak"}

// Ogni nome o alias che l'utente può scrivere, con il comando di Orb a cui corrisponde.
var aliases = map[string]string{
	"install":      "install",
	"add":          "install",
	"-S":           "install",
	"in":           "install",
	"-i":           "install",
	"remove":       "remove",
	"uninstall":    "remove",
	"-R":           "remove",
	"rm":           "remove",
	"del":          "remove",
	"erase":        "remove",
	"removedeps":   "removedeps",
	"-Rs":          "removedeps",
	"update":       "update",
	"refresh":      "update",
	"-Sy":          "update",
	"ref":          "update",
	"updateall":    "updateall",
	"upgrade":      "updateall",
	"-Syu":         "updateall",
	"-Suy":         "updateall", // accettato in silenzio, non compare nell'aiuto
	"dup":          "updateall",
	"full-upgrade": "updateall",
	"search":       "search",
	"-Ss":          "search",
	"se":           "search",
	"list":         "list",
	"ls":           "list",
	"-Q":           "list",
	"info":         "info",
	"show":         "info",
	"-Si":          "info",
	"if":           "info",
	"help":         "help",
	"-h":           "help",
	"--help":       "help",
}

const helpText = `Orb - un solo comando per tutti i gestori di pacchetti

Uso: orb <comando> [pacchetto] [opzioni]

Comandi (nome e alias):
  install      add, -S, in, -i                  Installa un pacchetto
  remove       uninstall, -R, rm, del, erase    Rimuove un pacchetto
  removedeps   -Rs                              Rimuove un pacchetto con le sue dipendenze
  update       refresh, -Sy, ref                Con un nome aggiorna quel pacchetto,
                                                senza argomenti aggiorna l'elenco dei pacchetti
  updateall    upgrade, -Syu, dup, full-upgrade Aggiorna tutto il sistema
  search       -Ss, se                          Cerca un pacchetto su tutti i gestori
  list         ls, -Q                           Elenca i pacchetti installati
  info         show, -Si, if                    Mostra i dettagli di un pacchetto
  run          run <gestore> <argomenti>        Passa un comando così com'è a un gestore

Opzioni:
  --from <gestore>   Usa direttamente quel gestore, senza menu
  -y, --yes          Salta la conferma
`

type options struct {
	command string
	name    string
	from    string
	yes     bool
}

func main() {
	if len(os.Args) < 2 {
		fmt.Print(helpText)
		return
	}
	if os.Args[1] == "run" {
		runPassthrough(os.Args[2:])
		return
	}

	opts := parseArgs(os.Args[1:])
	if opts.command == "" {
		fmt.Print(helpText)
		return
	}
	command, known := aliases[opts.command]
	if !known {
		fmt.Println("Comando sconosciuto:", opts.command)
		fmt.Println("Scrivi 'orb help' per vedere i comandi.")
		return
	}
	if command == "help" {
		fmt.Print(helpText)
		return
	}

	installed := findPkgManagers()
	if len(installed) == 0 {
		fmt.Println("Nessun gestore di pacchetti supportato trovato")
		return
	}

	switch command {
	case "install", "remove", "removedeps":
		if opts.name == "" {
			fmt.Println("Specifica il nome del pacchetto")
			return
		}
		manager := chooseManager(installed, opts.from)
		if manager == "" {
			fmt.Println("Nessun gestore scelto")
			return
		}
		if !confirm("Vuoi continuare?", opts.yes) {
			return
		}
		report(runAction(manager, command, opts.name))

	case "update":
		if opts.name != "" {
			manager := chooseManager(installed, opts.from)
			if manager == "" {
				fmt.Println("Nessun gestore scelto")
				return
			}
			if !confirm("Vuoi continuare?", opts.yes) {
				return
			}
			report(runAction(manager, "update", opts.name))
			return
		}
		// Senza nome: aggiornare solo l'elenco può causare aggiornamenti parziali.
		if !interactive() && !opts.yes {
			fmt.Println("Terminale non interattivo: usa -y per confermare")
			return
		}
		fmt.Println("Aggiornare solo l'elenco dei pacchetti può causare aggiornamenti parziali e rompere dei pacchetti.")
		if confirm("Aggiornare invece tutto il sistema?", opts.yes) {
			updateAll(installed)
			return
		}
		for _, manager := range visible(installed) {
			fmt.Println("==", manager, "==")
			report(runAction(manager, "refresh", ""))
		}

	case "updateall":
		if !confirm("Vuoi aggiornare tutto il sistema?", opts.yes) {
			return
		}
		updateAll(installed)

	case "search":
		if opts.name == "" {
			fmt.Println("Specifica il nome del pacchetto")
			return
		}
		for _, manager := range selectedManagers(installed, opts.from) {
			search(manager, opts.name)
		}

	case "info":
		if opts.name == "" {
			fmt.Println("Specifica il nome del pacchetto")
			return
		}
		manager := chooseManager(installed, opts.from)
		if manager == "" {
			fmt.Println("Nessun gestore scelto")
			return
		}
		report(runAction(manager, "info", opts.name))

	case "list":
		for _, manager := range selectedManagers(installed, opts.from) {
			fmt.Println("==", manager, "==")
			report(runAction(manager, "list", ""))
		}
	}
}

// parseArgs separa le opzioni (-y, --from) dalle parole del comando.
func parseArgs(args []string) options {
	var opts options
	var words []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-y", "--yes":
			opts.yes = true
		case "--from":
			if i+1 < len(args) {
				i++
				opts.from = args[i]
			}
		default:
			words = append(words, args[i])
		}
	}
	if len(words) > 0 {
		opts.command = words[0]
	}
	if len(words) > 1 {
		opts.name = words[1]
	}
	return opts
}

// interactive dice se c'è una persona che può premere un tasto.
func interactive() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// confirm fa la domanda [S/n]: Invio, s e S valgono sì.
func confirm(question string, yes bool) bool {
	if yes {
		return true
	}
	if !interactive() {
		fmt.Println("Terminale non interattivo: usa -y per confermare")
		return false
	}
	var answer string
	fmt.Print(question + " [S/n] ")
	fmt.Scanln(&answer)
	return answer == "s" || answer == "S" || answer == ""
}

func report(err error) {
	if err != nil {
		fmt.Println("errore:", err)
	}
}

// ---------- rilevamento dei gestori ----------

func detect(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func findPkgManagers() []string {
	var installed []string
	for _, manager := range knownManagers {
		if detect(manager) {
			installed = append(installed, manager)
		}
	}
	return installed
}

// aurHelper restituisce l'helper AUR da usare: paru se c'è (è più veloce), altrimenti yay.
func aurHelper(installed []string) string {
	if slices.Contains(installed, "paru") {
		return "paru"
	}
	if slices.Contains(installed, "yay") {
		return "yay"
	}
	return ""
}

// skipReason dice perché un gestore va saltato (vuoto se non va saltato).
func skipReason(manager string, installed []string) string {
	helper := aurHelper(installed)
	if manager == "pacman" && helper != "" {
		return "coperto da " + helper
	}
	if manager == "yay" && slices.Contains(installed, "paru") {
		return "coperto da paru"
	}
	return ""
}

// visible restituisce i gestori da usare, senza quelli coperti da un altro.
func visible(installed []string) []string {
	var result []string
	for _, manager := range installed {
		if skipReason(manager, installed) == "" {
			result = append(result, manager)
		}
	}
	return result
}

// selectedManagers tiene conto di --from.
func selectedManagers(installed []string, from string) []string {
	if from == "" {
		return visible(installed)
	}
	if !slices.Contains(installed, from) {
		fmt.Println("Gestore non disponibile:", from)
		return nil
	}
	return []string{from}
}

// chooseManager restituisce il gestore scelto, o "" se non ce n'è nessuno.
func chooseManager(installed []string, from string) string {
	choices := selectedManagers(installed, from)
	if len(choices) == 0 {
		return ""
	}
	if len(choices) == 1 {
		return choices[0]
	}
	if !interactive() {
		fmt.Println("Più gestori disponibili:", choices)
		fmt.Println("Usa --from <gestore> per sceglierne uno.")
		return ""
	}
	for i, manager := range choices {
		fmt.Println(i+1, manager)
	}
	var choice int
	fmt.Print("Scegli: ")
	fmt.Scanln(&choice)
	if choice < 1 || choice > len(choices) {
		return ""
	}
	return choices[choice-1]
}

// ---------- costruzione ed esecuzione dei comandi ----------

// flagsFor restituisce le opzioni di un gestore per un'azione (nil se non la supporta).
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
		case "update", "updateall":
			return []string{"update", "-y"}
		case "refresh":
			return []string{"update", "--appstream"}
		default:
			return nil
		}
	}
	switch action {
	case "install", "update":
		return []string{"-S", "--noconfirm"}
	case "remove":
		return []string{"-R", "--noconfirm"}
	case "removedeps":
		return []string{"-Rs", "--noconfirm"}
	case "info":
		return []string{"-Si"}
	case "list":
		return []string{"-Q"}
	case "updateall":
		return []string{"-Syu", "--noconfirm"}
	case "refresh":
		return []string{"-Sy"}
	default:
		return nil
	}
}

// buildCmd costruisce il comando completo: gestore, opzioni, nome e sudo (solo per pacman).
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

// excmd esegue un programma mostrando l'output a schermo e lasciando rispondere alle domande.
func excmd(program string, args []string) error {
	cmd := exec.Command(program, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func runAction(manager, action, name string) error {
	if flagsFor(manager, action) == nil {
		return fmt.Errorf("%s non supporta questa azione", manager)
	}
	cmd := buildCmd(manager, action, name)
	return excmd(cmd[0], cmd[1:])
}

// runPassthrough passa un comando così com'è a un gestore, aggiungendo sudo solo per pacman.
func runPassthrough(args []string) {
	if len(args) == 0 {
		fmt.Println("Uso: orb run <gestore> <argomenti>")
		return
	}
	cmd := args
	if args[0] == "pacman" {
		cmd = append([]string{"sudo"}, args...)
	}
	report(excmd(cmd[0], cmd[1:]))
}

// ---------- comandi più lunghi ----------

func search(manager, name string) {
	fmt.Println("==", manager, "==")
	flag := "-Ss"
	if manager == "flatpak" {
		flag = "search"
	}
	out, err := exec.Command(manager, flag, name).Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			fmt.Println("nessun risultato")
			return
		}
		fmt.Println("errore:", err)
		return
	}
	fmt.Println(string(out))
}

func updateAll(installed []string) {
	// Con pacman senza helper serve sudo: la password si chiede una volta, all'inizio.
	if slices.Contains(installed, "pacman") && aurHelper(installed) == "" {
		excmd("sudo", []string{"-v"})
	}

	var summary []string
	for _, manager := range installed {
		if reason := skipReason(manager, installed); reason != "" {
			summary = append(summary, manager+": "+reason)
			continue
		}
		fmt.Println("==", manager, "==")
		err := runAction(manager, "updateall", "")
		if err != nil {
			fmt.Println("errore:", err)
			summary = append(summary, manager+": fallito")
		} else {
			summary = append(summary, manager+": ok")
		}
	}

	fmt.Println()
	fmt.Println("Riepilogo:")
	for _, line := range summary {
		fmt.Println(" ", line)
	}
}

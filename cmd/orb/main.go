package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args)<2 {
		fmt.Println("help")
		return
	
	}
switch os.Args[1]{
	default:
		fmt.Println("Comando sconosciuto")
	case "install", "add", "-S":
		fmt.Println("Vuoi installare?")
	case "remove", "-R", "uninstall":
		fmt.Println("vuoi disinstallare?")
	case "removedeps", "-Rs":
		fmt.Println("Vuoi disinstallare il pacchetto e le sue dipendenze?")
	case "update", "-Sy", "refresh":
		fmt.Println("Vuoi aggiornare l'elenco dei pacchetti?")
	case "updateall", "-Syu", "upgrade":
		fmt.Println("Vuoi aggiornare tutti i pacchetti?")
	case "search":
		fmt.Println("Vuoi cercare un pacchetto?")
	case "info":
		fmt.Println("Vuoi vedere le informazioni di un pacchetto?")
	case "list":
		fmt.Println("Vuoi vedere la lista  dei pacchetti installati")
	
	}
}


package main

// Dieses Programm liest einen Text ein und gibt ihn in allen Varianten
// der Bibliothek `asciiart` aus. Das Einlesen in `main` ist vorgegeben;
// die Aufgabe ist die Ausgabe.

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Text: ")
	text, _ := reader.ReadString('\n')
	printVariants(text)
	// Eine ganze Zeile einlesen:
	// - `fmt.Scan` hört beim ersten Leerzeichen auf, ein Text
	//   besteht aber meist aus mehreren Wörtern.
	// - `bufio.NewReader(os.Stdin)` liest die Eingabe, und `ReadString('\n')`
	//   liefert alles bis einschließlich des Zeilenumbruchs.
}

// printVariants erwartet einen Text, entfernt Leerzeichen und Zeilenumbrüche
// am Anfang und Ende und gibt ihn dann in allen Varianten aus: zuerst mit
// großen Anfangsbuchstaben, darunter in Großbuchstaben und nach einer
// Leerzeile als Banner.
//
// TODO
func printVariants(text string) {
}

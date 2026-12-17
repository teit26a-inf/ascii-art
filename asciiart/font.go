package asciiart

// Diese Aufgaben schneiden einzelne Buchstaben aus einer Schrift aus.
// Die Schrift ist ein Bild aus fünf Zeilen, in dem alle Buchstaben
// nebeneinander stehen, jeder fünf Zeichen breit und mit `#` gezeichnet.
// Zwischen zwei Buchstaben steht im Bild eine Spalte aus Leerzeichen.

import "strings"

// letterWidth ist die Breite jedes Buchstabens der Schrift in Zeichen.
const letterWidth = 5

// fontLetters enthält die Zeichen der Schrift in der Reihenfolge, in der sie
// im Bild `font` stehen: das Zeichen `fontLetters[i]` beginnt im Bild
// in der Spalte `i * (letterWidth + 1)`. Auch das Leerzeichen gehört dazu.
var fontLetters = strings.Split("ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÜ .!?", "")

// font ist das Bild der Schrift, eine Zeile des Bildes pro Element.
// Alle Zeilen sind gleich lang und bestehen nur aus `#` und Leerzeichen.
var font = []string{
	" ###  ####   #### ####  ##### #####  #### #   # ##### ##### #   # #     #   # #   #  ###  ####   ###  ####   #### ##### #   # #   # #   # #   # #   # #####  # #   # #   # #                #    ### ",
	"#   # #   # #     #   # #     #     #     #   #   #       # #  #  #     ## ## ##  # #   # #   # #   # #   # #       #   #   # #   # #   #  # #   # #     #   ###   ###                      #   #   #",
	"##### ####  #     #   # ####  ####  #  ## #####   #       # ###   #     # # # # # # #   # ####  # # # ####   ###    #   #   # #   # # # #   #     #     #   #   # #   # #   #               #      # ",
	"#   # #   # #     #   # #     #     #   # #   #   #   #   # #  #  #     #   # #  ## #   # #     #  #  #  #      #   #   #   #  # #  ## ##  # #    #    #    ##### #   # #   #                        ",
	"#   # ####   #### ####  ##### #      #### #   # #####  ###  #   # ##### #   # #   #  ###  #      ## # #   # ####    #    ###    #   #   # #   #   #   ##### #   #  ###   ###          #     #     #  ",
}

// CutColumns erwartet ein Bild `picture`, eine Zeile pro Element, eine
// Spalte `start` und eine Breite `width` und liefert den Ausschnitt des Bildes
// mit den Spalten `start` bis `start+width-1`, wieder eine Zeile pro Element.
// Alle Zeilen müssen dafür lang genug sein. Für das Bild aus den Zeilen
// "abcdef" und "ghijkl" mit `2` und `3` sind das die Zeilen "cde" und "ijk".
//
// TODO
func CutColumns(picture []string, start, width int) []string {
	return nil
}

// Glyph erwartet ein einzelnes Zeichen `letter` und liefert sein Bild aus der
// Schrift: fünf Zeilen mit je `letterWidth` Zeichen. Für Zeichen, die nicht
// in `fontLetters` stehen, auch für Kleinbuchstaben, liefert sie das Bild
// des Fragezeichens "?".
//
// TODO
func Glyph(letter string) []string {
	return nil
}

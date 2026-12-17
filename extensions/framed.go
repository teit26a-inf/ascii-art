package extensions

// Diese Aufgaben ergänzen weitere Varianten der Ausgabe. Verwenden Sie die
// Funktionen der Bibliothek `asciiart`, statt sie nachzubauen.
// Zuerst bekommt das Banner einen Rahmen aus Sternen.
// Die Bilder bestehen hier nur aus Zeichen, die ein Byte belegen, wie `#`,
// `*` und Leerzeichen. `len` liefert deshalb die Anzahl der Zeichen einer Zeile.

// Width erwartet ein Bild, eine Zeile pro Element, und liefert die Länge
// seiner längsten Zeile. Für ein Bild ohne Zeilen liefert sie `0`.
//
// TODO
func Width(picture []string) int {
	return 0
}

// PadRight erwartet eine Zeile `row` und eine Breite `width` und liefert die
// Zeile, mit Leerzeichen am Ende auf `width` Zeichen verlängert.
// Ist die Zeile schon so lang oder länger, liefert sie sie unverändert.
// Aus "ab" wird mit `4` so "ab  ".
//
// TODO
func PadRight(row string, width int) string {
	return ""
}

// Frame erwartet ein Bild und liefert es mit einem Rahmen aus Sternen `*`:
// oben und unten eine Zeile nur aus Sternen, links und rechts neben jeder
// Zeile ein Stern, und zwischen Bild und Rahmen jeweils ein Leerzeichen.
// Kürzere Zeilen werden dafür mit `PadRight` auf die Breite des Bildes
// verlängert. Aus den Zeilen "ab" und "c" wird so:
//
//	******
//	* ab *
//	* c  *
//	******
//
// TODO
func Frame(picture []string) []string {
	return nil
}

// PrintFramed erwartet einen Text und gibt sein Banner mit einem Rahmen aus.
//
// TODO
func PrintFramed(text string) {
}

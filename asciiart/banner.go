package asciiart

// Diese Aufgaben setzen aus den Bildern der einzelnen Buchstaben ein Bild
// für einen ganzen Text zusammen, ein Banner, und geben es aus.
// Ein Bild ist eine Liste von Zeilen, also `[]string`;
// eine Liste von Bildern ist deshalb ein `[][]string`.

// Glyphs erwartet einen Text und liefert die Bilder seiner Zeichen aus der
// Schrift, ein Bild pro Zeichen in der Reihenfolge des Textes.
// Kleinbuchstaben werden dafür vorher in Großbuchstaben umgewandelt.
// Für den leeren Text liefert sie eine leere Liste.
//
// TODO
func Glyphs(text string) [][]string {
	return nil
}

// SideBySide erwartet eine Liste von Bildern, die alle gleich viele Zeilen
// haben, und liefert ein Bild, in dem sie nebeneinander stehen,
// mit einem Leerzeichen Abstand zwischen zwei Bildern.
// Jede Zeile des Ergebnisses besteht also aus den Zeilen der Bilder
// an derselben Position. Aus den Bildern mit den Zeilen "ab", "cd" und
// "e", "f" wird so das Bild mit den Zeilen "ab e" und "cd f".
// Für eine leere Liste liefert sie ein Bild ohne Zeilen.
//
// TODO
func SideBySide(pictures [][]string) []string {
	return nil
}

// Banner erwartet einen Text und liefert sein Bild in der Schrift:
// die Bilder seiner Zeichen nebeneinander, mit einem Leerzeichen Abstand.
// Für den leeren Text liefert sie ein Bild ohne Zeilen.
//
// TODO
func Banner(text string) []string {
	return nil
}

// PrintPicture erwartet ein Bild und gibt jede seiner Zeilen in einer eigenen
// Zeile aus, jeweils ohne die Leerzeichen am Ende der Zeile.
//
// TODO
func PrintPicture(picture []string) {
}

// PrintBanner erwartet einen Text und gibt sein Bild in der Schrift aus,
// ohne Leerzeichen am Ende der Zeilen.
//
// TODO
func PrintBanner(text string) {
}

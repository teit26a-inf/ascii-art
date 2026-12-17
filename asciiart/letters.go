// Package asciiart gibt Texte in verschiedenen Varianten aus:
// mit großen Anfangsbuchstaben, ganz in Großbuchstaben und als
// mehrzeiliges Bild aus Zeichen, als sogenannte ASCII-Art.
package asciiart

// Diese Aufgaben sind die Grundlage für alle Varianten: eine Position in einer
// Liste finden und einen einzelnen Buchstaben in einen Großbuchstaben umwandeln.
// Ein einzelnes Zeichen wird als String übergeben, z. B. "a".

import "strings"

// lowerLetters enthält die Kleinbuchstaben, die umgewandelt werden.
var lowerLetters = strings.Split("abcdefghijklmnopqrstuvwxyzäöü", "")

// upperLetters enthält die passenden Großbuchstaben in derselben Reihenfolge
// wie `lowerLetters`: Zu `lowerLetters[i]` gehört `upperLetters[i]`.
var upperLetters = strings.Split("ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÜ", "")

// IndexOf erwartet eine Liste `list` und einen String `s` und liefert die
// erste Position, an der `s` in der Liste steht, gezählt ab `0`.
// Kommt `s` in der Liste nicht vor, liefert sie `-1`.
//
// TODO
func IndexOf(list []string, s string) int {
	return 0
}

// UpperLetter erwartet ein einzelnes Zeichen `letter`. Ist es ein
// Kleinbuchstabe aus `lowerLetters`, liefert sie den passenden Großbuchstaben,
// z. B. "A" für "a" und "Ä" für "ä". Alle anderen Zeichen liefert sie
// unverändert zurück, z. B. "A", "ß", "7" und " ".
//
// TODO
func UpperLetter(letter string) string {
	return ""
}

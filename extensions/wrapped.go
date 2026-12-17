package extensions

// Diese Aufgaben verteilen einen langen Text auf mehrere Banner untereinander,
// damit keine Zeile breiter als z. B. ein Fenster mit `80` Zeichen wird.
// Die Wörter werden dafür der Reihe nach auf Zeilen verteilt, solange sie passen.

// BannerWidth erwartet einen Text und liefert die Breite seines Banners
// in Zeichen, für den leeren Text `0`. Das Banner von "Hi" ist z. B.
// `11` Zeichen breit: zwei Buchstaben mit je `5` und ein Leerzeichen Abstand.
//
// TODO
func BannerWidth(text string) int {
	return 0
}

// Wrap erwartet einen Text und eine Breite `width` und verteilt die Wörter
// des Textes der Reihe nach auf Zeilen. Eine Zeile nimmt so viele Wörter auf,
// wie passen, ohne dass ihr Banner breiter als `width` Zeichen wird; das
// nächste Wort beginnt dann eine neue Zeile. Ein Wort, das allein schon zu
// breit ist, bekommt eine eigene Zeile. In jeder Zeile steht zwischen zwei
// Wörtern genau ein Leerzeichen. Sie liefert die Liste der Zeilen,
// für einen Text ohne Wörter eine leere Liste.
//
// TODO
func Wrap(text string, width int) []string {
	return nil
}

// PrintWrapped erwartet einen Text und eine Breite `width` und gibt den Text
// als Banner aus, auf Zeilen verteilt wie mit `Wrap`: ein Banner pro Zeile
// und zwischen zwei Bannern eine Leerzeile.
//
// TODO
func PrintWrapped(text string, width int) {
}

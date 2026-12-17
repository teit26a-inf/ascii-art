# ASCII-Art

Bei dieser Übung geht es darum, Texte in verschiedenen Formaten auszugeben:

- mit einem Großbuchstaben am Anfang jedes Wortes ("Hallo Welt")
- ganz in Großbuchstaben ("HALLO WELT")
- groß als Bild aus Zeichen, als sogenannte ASCII-Art:

```text
#   #  ###  #     #      ###
#   # #   # #     #     #   #
##### ##### #     #     #   #
#   # #   # #     #     #   #
#   # #   # ##### #####  ###
```

Hier entsteht eine Bibliothek mit Funktionen, die einen Text in diesen
Varianten ausgeben, und mit Hilfsfunktionen, auf denen sie aufbauen.
Außerdem gibt es ein Programm, das sie verwendet, und weitere Varianten.

Die Buchstaben für das ASCII-Art-Bild stammen aus einer _Font_:
einem Bild aus fünf Zeilen, in dem alle Buchstaben nebeneinander stehen,
jeder fünf Zeichen breit. Für ein Banner werden die Buchstaben des Textes
aus diesem Bild ausgeschnitten und wieder nebeneinander gesetzt.

## Aufbau

- [`asciiart`](asciiart): die Bibliothek.
- [`extensions`](extensions): weitere Varianten, die auf der Bibliothek aufbauen.
- [`cmd`](cmd): das Programm `banner`.

## Aufgaben

Für jede Funktion sind Name, Parameter und eine Beschreibung im Kommentar
vorgegeben, die erwarteten Ergebnisse stehen in den Tests.
Zu schreiben ist jeweils der Rumpf der Funktion.
Empfohlene Reihenfolge:

1. [`asciiart/letters.go`](asciiart/letters.go): `IndexOf` und `UpperLetter`,
   eine Position in einer Liste finden und einen Buchstaben in einen Großbuchstaben umwandeln.
2. [`asciiart/text.go`](asciiart/text.go): `Capitalize` und `PrintCapitalized`
   für große Anfangsbuchstaben, dann `Upper` und `PrintUpper` für Großbuchstaben.
3. [`asciiart/font.go`](asciiart/font.go): `CutColumns` und `Glyph`,
   einen Buchstaben aus dem Bild der Schrift ausschneiden.
4. [`asciiart/banner.go`](asciiart/banner.go): `Glyphs`, `SideBySide`, `Banner`,
   `PrintPicture` und `PrintBanner`, die Buchstaben eines Textes nebeneinander setzen
   und ausgeben.
5. [`cmd/banner/main.go`](cmd/banner/main.go): `printVariants`.
   Das Einlesen in `main` ist vorgegeben.
6. [`extensions/framed.go`](extensions/framed.go): `Width`, `PadRight`, `Frame`
   und `PrintFramed`, ein Banner mit einem Rahmen.
7. [`extensions/selfdrawn.go`](extensions/selfdrawn.go): `Replace`, `SelfDrawnBanner`
   und `PrintSelfDrawn`, jeden Buchstaben mit sich selbst zeichnen.
8. Weiterführend: [`extensions/wrapped.go`](extensions/wrapped.go): `BannerWidth`,
   `Wrap` und `PrintWrapped`, einen langen Text auf mehrere Banner verteilen.

Die Tests späterer Aufgaben schlagen fehl, bis diese gelöst sind.
Einzelne Tests lassen sich gezielt ausführen,
z. B. mit `go test ./asciiart -run ExampleUpperLetter`.

## Hinweise

- Ein Zeichen ist hier ein String wie "a". `strings.Split(text, "")` zerlegt
  einen Text in solche Zeichen, auch Umlaute wie "ä".
- Ein Bild ist eine Liste von Zeilen, also `[]string`, und eine Liste von Bildern
  ein `[][]string`.
- `row[a:b]` zählt Bytes, nicht Zeichen. Für das Bild der Schrift passt das, weil es
  nur aus `#` und Leerzeichen besteht. Ein Umlaut belegt aber zwei Bytes; deshalb sind
  die Buchstaben selbst in Listen gespeichert und nicht in einem String.
- Leerzeichen am Ende einer Zeile sind in der Ausgabe nicht zu sehen. Die Funktionen,
  die Bilder ausgeben, lassen sie weg; die Tests zeigen Bilder deshalb mit
  Anführungszeichen, wo es auf sie ankommt.
- Die Standardbibliothek kann vieles davon schon, z. B. `strings.ToUpper`.
  Hier geht es darum, es mit Listen und Schleifen selbst nachzubauen.

## Ausführen

Im Verzeichnis dieser Einheit (dort, wo die Datei `go.mod` liegt):

- `go test ./...`: führt alle Tests aus.
- `go run ./cmd/banner`: fragt nach einem Text und gibt ihn in allen Varianten aus.

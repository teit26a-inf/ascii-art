package asciiart

import (
	"fmt"
	"testing"
)

// printQuoted gibt jede Zeile eines Bildes in Anführungszeichen aus,
// damit auch Leerzeichen am Ende einer Zeile zu sehen sind.
func printQuoted(picture []string) {
	for _, row := range picture {
		fmt.Printf("%q\n", row)
	}
}

// TestFont prüft, dass das Bild der Schrift zu `fontLetters` passt.
func TestFont(t *testing.T) {
	if len(font) != 5 {
		t.Errorf("Das Bild der Schrift hat %d statt 5 Zeilen.", len(font))
	}
	want := len(fontLetters)*(letterWidth+1) - 1
	for i, row := range font {
		if len(row) != want {
			t.Errorf("Die Zeile %d der Schrift ist %d statt %d Zeichen lang.", i, len(row), want)
		}
	}
}

func ExampleCutColumns() {
	picture := []string{"abcdef", "ghijkl"}
	printQuoted(CutColumns(picture, 2, 3))
	printQuoted(CutColumns(picture, 0, 1))
	printQuoted(CutColumns(picture, 4, 2))
	fmt.Println(len(CutColumns([]string{}, 0, 3)))

	// Output:
	// "cde"
	// "ijk"
	// "a"
	// "g"
	// "ef"
	// "kl"
	// 0
}

func ExampleGlyph() {
	printQuoted(Glyph("A"))
	fmt.Println()
	printQuoted(Glyph("B"))
	fmt.Println()
	printQuoted(Glyph("Ü"))
	fmt.Println()
	printQuoted(Glyph(" "))
	fmt.Println()
	printQuoted(Glyph("?"))
	fmt.Println()
	printQuoted(Glyph("a"))

	// Output:
	// " ### "
	// "#   #"
	// "#####"
	// "#   #"
	// "#   #"
	//
	// "#### "
	// "#   #"
	// "#### "
	// "#   #"
	// "#### "
	//
	// " # # "
	// "     "
	// "#   #"
	// "#   #"
	// " ### "
	//
	// "     "
	// "     "
	// "     "
	// "     "
	// "     "
	//
	// " ### "
	// "#   #"
	// "   # "
	// "     "
	// "  #  "
	//
	// " ### "
	// "#   #"
	// "   # "
	// "     "
	// "  #  "
}

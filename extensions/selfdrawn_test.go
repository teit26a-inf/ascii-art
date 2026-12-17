package extensions

import "fmt"

func ExampleReplace() {
	picture := []string{"# #", " # "}
	printQuoted(Replace(picture, "#", "X"))
	printQuoted(Replace(picture, " ", "."))
	printQuoted(picture)
	fmt.Println(len(Replace([]string{}, "#", "X")))

	// Output:
	// "X X"
	// " X "
	// "#.#"
	// ".#."
	// "# #"
	// " # "
	// 0
}

func ExampleSelfDrawnBanner() {
	printQuoted(SelfDrawnBanner("Hi!"))
	fmt.Println(len(SelfDrawnBanner("")))

	// Output:
	// "H   H IIIII   !  "
	// "H   H   I     !  "
	// "HHHHH   I     !  "
	// "H   H   I        "
	// "H   H IIIII   !  "
	// 0
}

func ExamplePrintSelfDrawn() {
	PrintSelfDrawn("Oha")

	// Output:
	//  OOO  H   H  AAA
	// O   O H   H A   A
	// O   O HHHHH AAAAA
	// O   O H   H A   A
	//  OOO  H   H A   A
}

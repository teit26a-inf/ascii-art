package asciiart

import "fmt"

func ExampleGlyphs() {
	fmt.Println(len(Glyphs("Hallo")))
	fmt.Println(len(Glyphs("")))
	glyphs := Glyphs("ab")
	printQuoted(glyphs[0])
	fmt.Println()
	printQuoted(glyphs[1])

	// Output:
	// 5
	// 0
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
}

func ExampleSideBySide() {
	printQuoted(SideBySide([][]string{{"ab", "cd"}, {"e", "f"}}))
	fmt.Println()
	printQuoted(SideBySide([][]string{{"a"}, {"b"}, {"c"}}))
	fmt.Println()
	printQuoted(SideBySide([][]string{{"ab ", "cd "}}))
	fmt.Println()
	fmt.Println(len(SideBySide([][]string{})))

	// Output:
	// "ab e"
	// "cd f"
	//
	// "a b c"
	//
	// "ab "
	// "cd "
	//
	// 0
}

func ExampleBanner() {
	printQuoted(Banner("Hi!"))
	fmt.Println(len(Banner("")))

	// Output:
	// "#   # #####   #  "
	// "#   #   #     #  "
	// "#####   #     #  "
	// "#   #   #        "
	// "#   # #####   #  "
	// 0
}

func ExamplePrintPicture() {
	PrintPicture([]string{"ab  ", " c ", "d"})
	PrintPicture([]string{"# # ", " #  ", "# # "})

	// Output:
	// ab
	//  c
	// d
	// # #
	//  #
	// # #
}

func ExamplePrintBanner() {
	PrintBanner("Hallo")
	fmt.Println()
	PrintBanner("Grüße?")

	// Output:
	// #   #  ###  #     #      ###
	// #   # #   # #     #     #   #
	// ##### ##### #     #     #   #
	// #   # #   # #     #     #   #
	// #   # #   # ##### #####  ###
	//
	//  #### ####   # #   ###  #####  ###
	// #     #   #       #   # #     #   #
	// #  ## ####  #   #    #  ####     #
	// #   # #  #  #   #       #
	//  #### #   #  ###    #   #####   #
}

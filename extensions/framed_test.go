package extensions

import "fmt"

// printQuoted gibt jede Zeile eines Bildes in Anführungszeichen aus,
// damit auch Leerzeichen am Ende einer Zeile zu sehen sind.
func printQuoted(picture []string) {
	for _, row := range picture {
		fmt.Printf("%q\n", row)
	}
}

func ExampleWidth() {
	fmt.Println(Width([]string{"ab", "abcd", "a"}))
	fmt.Println(Width([]string{"#   # #####"}))
	fmt.Println(Width([]string{"", ""}))
	fmt.Println(Width([]string{}))

	// Output:
	// 4
	// 11
	// 0
	// 0
}

func ExamplePadRight() {
	fmt.Printf("%q\n", PadRight("ab", 4))
	fmt.Printf("%q\n", PadRight("", 3))
	fmt.Printf("%q\n", PadRight("abc", 3))
	fmt.Printf("%q\n", PadRight("abc", 2))

	// Output:
	// "ab  "
	// "   "
	// "abc"
	// "abc"
}

func ExampleFrame() {
	printQuoted(Frame([]string{"ab", "c"}))
	fmt.Println()
	printQuoted(Frame([]string{"x"}))
	fmt.Println()
	printQuoted(Frame([]string{}))

	// Output:
	// "******"
	// "* ab *"
	// "* c  *"
	// "******"
	//
	// "*****"
	// "* x *"
	// "*****"
	//
	// "****"
	// "****"
}

func ExamplePrintFramed() {
	PrintFramed("Hi")

	// Output:
	// ***************
	// * #   # ##### *
	// * #   #   #   *
	// * #####   #   *
	// * #   #   #   *
	// * #   # ##### *
	// ***************
}

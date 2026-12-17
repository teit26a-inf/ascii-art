package asciiart

import "fmt"

func ExampleCapitalize() {
	fmt.Println(Capitalize("hallo wELT"))
	fmt.Println(Capitalize("über sieben brücken"))
	fmt.Println(Capitalize("Schon Groß"))
	fmt.Printf("%q\n", Capitalize("  zwei  leerzeichen "))
	fmt.Println(Capitalize("ein (kleiner) test"))
	fmt.Printf("%q\n", Capitalize(""))

	// Output:
	// Hallo WELT
	// Über Sieben Brücken
	// Schon Groß
	// "  Zwei  Leerzeichen "
	// Ein (kleiner) Test
	// ""
}

func ExamplePrintCapitalized() {
	PrintCapitalized("hallo welt")
	PrintCapitalized("guten morgen, liebe sorgen")

	// Output:
	// Hallo Welt
	// Guten Morgen, Liebe Sorgen
}

func ExampleUpper() {
	fmt.Println(Upper("hallo welt"))
	fmt.Println(Upper("Grüße, Welt!"))
	fmt.Println(Upper("SCHON GROSS"))
	fmt.Printf("%q\n", Upper(""))

	// Output:
	// HALLO WELT
	// GRÜßE, WELT!
	// SCHON GROSS
	// ""
}

func ExamplePrintUpper() {
	PrintUpper("hallo welt")
	PrintUpper("Ärger über Öl")

	// Output:
	// HALLO WELT
	// ÄRGER ÜBER ÖL
}

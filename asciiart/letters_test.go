package asciiart

import "fmt"

func ExampleIndexOf() {
	fruits := []string{"Apfel", "Birne", "Kiwi", "Birne"}
	fmt.Println(IndexOf(fruits, "Apfel"))
	fmt.Println(IndexOf(fruits, "Kiwi"))
	fmt.Println(IndexOf(fruits, "Birne"))
	fmt.Println(IndexOf(fruits, "Banane"))
	fmt.Println(IndexOf([]string{}, "Apfel"))

	// Output:
	// 0
	// 2
	// 1
	// -1
	// -1
}

func ExampleUpperLetter() {
	fmt.Println(UpperLetter("a"))
	fmt.Println(UpperLetter("z"))
	fmt.Println(UpperLetter("ä"))
	fmt.Println(UpperLetter("ü"))
	fmt.Println(UpperLetter("A"))
	fmt.Println(UpperLetter("ß"))
	fmt.Println(UpperLetter("7"))
	fmt.Printf("%q\n", UpperLetter(" "))

	// Output:
	// A
	// Z
	// Ä
	// Ü
	// A
	// ß
	// 7
	// " "
}

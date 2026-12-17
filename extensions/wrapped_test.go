package extensions

import "fmt"

func ExampleBannerWidth() {
	fmt.Println(BannerWidth("Hi"))
	fmt.Println(BannerWidth("A"))
	fmt.Println(BannerWidth("Grüße"))
	fmt.Println(BannerWidth("Hallo Welt"))
	fmt.Println(BannerWidth(""))

	// Output:
	// 11
	// 5
	// 29
	// 59
	// 0
}

func ExampleWrap() {
	fmt.Printf("%q\n", Wrap("Hallo schöne Welt", 80))
	fmt.Printf("%q\n", Wrap("Hallo schöne Welt", 40))
	fmt.Printf("%q\n", Wrap("Hallo Welt", 10))
	fmt.Printf("%q\n", Wrap("  viele   leerzeichen  ", 200))
	fmt.Printf("%q\n", Wrap("", 80))

	// Output:
	// ["Hallo schöne" "Welt"]
	// ["Hallo" "schöne" "Welt"]
	// ["Hallo" "Welt"]
	// ["viele leerzeichen"]
	// []
}

func ExamplePrintWrapped() {
	PrintWrapped("Hallo du da", 40)

	// Output:
	// #   #  ###  #     #      ###
	// #   # #   # #     #     #   #
	// ##### ##### #     #     #   #
	// #   # #   # #     #     #   #
	// #   # #   # ##### #####  ###
	//
	// ####  #   #       ####   ###
	// #   # #   #       #   # #   #
	// #   # #   #       #   # #####
	// #   # #   #       #   # #   #
	// ####   ###        ####  #   #
}

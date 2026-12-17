package main

func Example_printVariants() {
	printVariants("hallo welt\n")

	// Output:
	// Hallo Welt
	// HALLO WELT
	//
	// #   #  ###  #     #      ###        #   # ##### #     #####
	// #   # #   # #     #     #   #       #   # #     #       #
	// ##### ##### #     #     #   #       # # # ####  #       #
	// #   # #   # #     #     #   #       ## ## #     #       #
	// #   # #   # ##### #####  ###        #   # ##### #####   #
}

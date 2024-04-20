package quads
/***-----------FUNC A----------------------------***/
func QuadA(x, y int) {
	// If either the width(x) or height(y) is non-positive, return without printing anything.
	if x <= 0 || y <= 0 {
		return
	}
	// TOP
	for i := 0; i < x; i++ {
		// Print the first line of rectangle.
		if i == 0 || i == (x-1) {
			fmt.Print("o")
		} else if i > 0 && i < (x-1) {
			fmt.Print("-")
		}
	}

	fmt.Println()

	if y == 1 {
		return
	}

	// MIDDLE
	// Print the inner lines of the rectangle.

	for i := 0; i < (y - 2); i++ { // y-2 is the line above the last line(y-1)

		// if width is greater than 1 then print | for left side // and stay in the same line

		if x > 1 {
			fmt.Print("|")
		} else {
			fmt.Println("|")
		}
		if x > 1 {
			for j := 0; j < (x - 2); j++ {
				fmt.Print(" ")
			}

			// print | for left right side
			fmt.Println("|")
		}
	}
	// BOTTOM
	// Print the bottom line of the rectangle
	for i := 0; i < x; i++ {
		if i == 0 || i == (x-1) {
			fmt.Print("o")
		} else if i > 0 && i < (x-1) {
			fmt.Print("-")
		}
	}
	fmt.Println()
}
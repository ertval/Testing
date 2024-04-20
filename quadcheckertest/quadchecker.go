package main

import (
	"fmt"
	"os"
	"strconv"

	"quadchecker/quad"
)

func main() {
	// Take the quad function name and coordinates from command line
	if len(os.Args) < 4 {
		fmt.Println("Usage: quadchecker <quad_function_name> <width> <height>")
		return
	}
	quadName := os.Args[1]
	width, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Println("Width must be a valid integer.")
		return
	}
	height, err := strconv.Atoi(os.Args[3])
	if err != nil {
		fmt.Println("Height must be a valid integer.")
		return
	}

	// Call the appropriate quad function
	switch quadName {
	case "QuadA":
		quad.QuadA(width, height)
	case "QuadB":
		quad.QuadB(width, height)
	case "QuadC":
		quad.QuadC(width, height)
	case "QuadD":
		quad.QuadD(width, height)
	case "QuadE":
		quad.QuadE(width, height)
	default:
		fmt.Println("Invalid quad function name.")
	}
}

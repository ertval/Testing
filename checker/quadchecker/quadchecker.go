package main

import (
	"bufio"
	"fmt"
	"os"

	"quadchecker"
)

// "golang.org/x/text/width"

func main() {

	// Check if the file exists
	_, err = os.Stat(filePath)
	if err == nil {
		fmt.Printf("File '%s' exists in the folder.\n", filename)
	} else if os.IsNotExist(err) {
		fmt.Printf("File '%s' does not exist in the folder.\n", filename)
	} else {
		fmt.Println("Error:", err)
	}

	arg := os.Args[1:]

	println(len(arg))

	scanner := bufio.NewScanner(os.Stdin)

	var lines []string

	fmt.Println(scanner.Text())
	for scanner.Scan() {
		if scanner.Text() == "" {
			break
		}

		lines = append(lines, scanner.Text())

		fmt.Println("Received:", scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading standard input:", err)
	}

	for _, s := range lines {
		fmt.Println(s)
	}
	// quadAarray := quadchecker.QuadA(len(lines[0]), len(lines))
	quadBarray := quadchecker.QuadB(len(lines[0]), len(lines))
	// quadCarray := quadchecker.QuadC(len(lines[0]), len(lines))
	// quadDarray := quadchecker.QuadD(len(lines[0]), len(lines))
	// quadEarray := quadchecker.QuadE(len(lines[0]), len(lines))
	// for _, str := range quadBarray {
	// 	fmt.Println(str)
	// }

	// validate(lines)
	flag := true
	for i, s := range lines {
		if s != quadBarray[i] {
			flag = false
		}
	}
	if flag {
		fmt.Println("[QuadB]")
	}
}

// func validate(lines []string ) bool{

// 	leftUperCorner // lines[0][0]
// 	rightUperCorner // lines[0][(len(lines)-1)]
// 	leftBottomCorner
// 	rightBottomCorner

// 	width len(lines[0])
// 	hight len(lines)

// }

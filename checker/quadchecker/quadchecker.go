package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"quadchecker"
)

// "golang.org/x/text/width"

func main() {

	checkForExecutables()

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

	if len(lines) < 1 {
		return
	}
	for _, s := range lines {
		fmt.Println(s)
	}

	// quadAarray := quadchecker.QuadA(len(lines[0]), len(lines))
	quadAarray := quadchecker.QuadA(len(lines[0]), len(lines))
	// quadCarray := quadchecker.QuadC(len(lines[0]), len(lines))
	// quadDarray := quadchecker.QuadD(len(lines[0]), len(lines))
	// quadEarray := quadchecker.QuadE(len(lines[0]), len(lines))
	// for _, str := range quadBarray {
	// 	fmt.Println(str)
	// }

	// validate(lines)

	flag := true
	for i, s := range lines {
		if s != quadAarray[i] {
			flag = false
		}
	}
	if flag {
		fmt.Println("[QuadA]")
	}
}

func checkForExecutables() {

	filenames := []string{"quada", "quadb", "quadc", "quadd", "quade"}
	buildPaths := []string{"../quadAmain/quada.go", "../quadBmain/quadb.go", "../quadCmain/quadc.go", "../quadDmain/quadd.go", "../quadEmain/quade.go"}

	creatbin(filenames, buildPaths)
}

func creatbin(filenames []string, paths []string) {

	for i := 0; i < len(filenames); i++ {
		// Check if the file exists
		_, err := os.Stat(filenames[i])
		if err == nil {
			fmt.Printf("File '%s' exists in the folder.\n", filenames[i])

		} else if os.IsNotExist(err) {
			fmt.Printf("File '%s' does not exist in the folder.\n", filenames[i])
			cmd := exec.Command("go", "build", "-o", filenames[i], paths[i])
			_, err := cmd.CombinedOutput()
			if err != nil {
				fmt.Println("Error:", err)
				return
			}
			fmt.Println("file created ", filenames[i])
		} else {
			fmt.Println("Error:", err)
		}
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

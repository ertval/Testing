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

	filename := "quada"
	buildpath := "../quadAmain/quada.go"

	// Check if the file exists
	_, err := os.Stat(filename)
	if err == nil {
		fmt.Printf("File '%s' exists in the folder.\n", filename)

	} else if os.IsNotExist(err) {
		fmt.Printf("File '%s' does not exist in the folder.\n", filename)
		cmd := exec.Command("go", "build", "-o", filename, buildpath)
		output, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Println(string(output))
	} else {
		fmt.Println("Error:", err)
	}

	arg := os.Args[1:]

	// println(len(arg))

	if len(arg) < 1 {
		return
	}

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

// func validate(lines []string ) bool{

// 	leftUperCorner // lines[0][0]
// 	rightUperCorner // lines[0][(len(lines)-1)]
// 	leftBottomCorner
// 	rightBottomCorner

// 	width len(lines[0])
// 	hight len(lines)

// }

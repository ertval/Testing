package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"quadchecker"
	"strconv"
)

// "golang.org/x/text/width"

func main() {

	checkForExecutables()

	scanner := bufio.NewScanner(os.Stdin)

	var lines []string

	fmt.Println(scanner.Text())
	fmt.Println("Received:")

	for scanner.Scan() {
		if scanner.Text() == "" {
			break
		}

		lines = append(lines, scanner.Text())

		//fmt.Println(scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Error reading standard input:", err)
	}

	println(len(lines))
	if len(lines) < 1 {
		return
	}

	// quadAarray := quadchecker.QuadA(len(lines[0]), len(lines))
	// quadCarray := quadchecker.QuadC(len(lines[0]), len(lines))
	// quadDarray := quadchecker.QuadD(len(lines[0]), len(lines))
	// quadEarray := quadchecker.QuadE(len(lines[0]), len(lines))

	quadMatches := check(lines)
	count := 0

	for _, match := range quadMatches {
		if match != "" {
			count++
		}
	}

	if count < 1 {
		println("Not a quad function")
	} else {
		for _, match := range quadMatches {
			print(match)
			if match != "" {
				print(" || ")
			}
		}
	}

	println()
}

// return matching quads
func check(lines []string) []string {

	var quads []string

	println(lines[0])
	quads = append(quads, checkQuadA(lines))
	quads = append(quads, checkQuadB(lines))
	//quads = append(quads,checkQuadC(lines))
	//quads = append(quads,checkQuadD(lines))
	//quads = append(quads,checkQuadE(lines))

	return quads
}

func checkQuadB(lines []string) string {

	resp := ""
	quadBarray := quadchecker.QuadB(len(lines[0]), len(lines))

	flag := true

	for i, s := range lines {
		if s != quadBarray[i] {
			flag = false
		}
	}

	if flag {
		resp = "[QuadB] [" + strconv.Itoa(len(lines[0])) + "] [" + strconv.Itoa(len(lines)) + "]"
		return resp
	}

	return ""
}

func checkQuadA(lines []string) string {
	resp := ""

	quadAarray := quadchecker.QuadA(len(lines[0]), len(lines))

	flag := true

	for i, s := range lines {
		if s != quadAarray[i] {
			flag = false
		}
	}

	if flag {
		resp = "[QuadA] [" + strconv.Itoa(len(lines[0])) + "] [" + strconv.Itoa(len(lines)) + "]"
		return resp
	}

	return ""
}

func checkForExecutables() {

	filenames := []string{"quada", "quadb", "quadc", "quadd", "quade"}
	buildPaths := []string{"../quadAmain/quada.go", "../quadBmain/quadb.go", "../quadCmain/quadc.go", "../quadDmain/quadd.go", "../quadEmain/quade.go"}

	creatbin(filenames, buildPaths)
}

func creatbin(filenames []string, paths []string) {

	for i := 0; i < len(filenames); i++ {
		if i > 0 {
			continue
		}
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
			fmt.Println("please run again the last command ")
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

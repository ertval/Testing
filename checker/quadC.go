package quadchecker

import (
	"fmt"
)

func QuadC(x, y int) []string {
	if x <= 0 || y <= 0 {
		return nil
	}
	newarr := make([]string, x)
	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if i == 0 && j == 0 {
				fmt.Printf("A")
				newarr[i] += "A"
			} else if i == 0 && j == x-1 {
				fmt.Printf("A")
				newarr[i] += "A"
			} else if i == y-1 && j == 0 {
				fmt.Printf("C")
				newarr[i] += "C"
			} else if i == y-1 && j == x-1 {
				fmt.Printf("C")
				newarr[i] += "C"
			} else if i == 0 || i == y-1 {
				fmt.Printf("B")
				newarr[i] += "B"
			} else if j == 0 || j == x-1 {
				fmt.Printf("B")
				newarr[i] += "B"
			} else {
				fmt.Printf(" ")
				newarr[i] += " "
			}
		}
		fmt.Printf("\n")
	}
	return newarr
}

// func main() {
// 	args := os.Args[0:]
// 	arg1, _ := strconv.Atoi(args[1])
// 	arg2, _ := strconv.Atoi(args[2])
// 	QuadB(arg1, arg2)
// }

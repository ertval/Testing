package quadchecker

func QuadB(x, y int) []string {
	newarr := make([]string, x)
	if x <= 0 || y <= 0 {
		return nil
	}
	for i := 0; i < y; i++ {
		for j := 0; j < x; j++ {
			if i == 0 && j == 0 {
				newarr[i] += "o"
			} else if i == 0 && j == x-1 {
				newarr[i] += "o"
			} else if i == y-1 && j == 0 {
				newarr[i] += "o"
			} else if i == y-1 && j == x-1 {
				newarr[i] += "o"
			} else if i == 0 || i == y-1 {
				newarr[i] += "-"
			} else if j == 0 || j == x-1 {
				newarr[i] += "|"
			} else {
				newarr[i] += " "
			}
		}
	}
	return newarr
}

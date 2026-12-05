package recursive

//steps can be 1, 2, or 3
func StaircasePaths(n int) int {
	switch {
	case n < 0:
		return 0
	case n == 0:
		return 1
	case n == 1:
		return 1
	case n == 2:
		return 2
	case n == 3:
		return 4
	default:
		return StaircasePaths(n-1) + StaircasePaths(n-2) + StaircasePaths(n-3)
	}

}

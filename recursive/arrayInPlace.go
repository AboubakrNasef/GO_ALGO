package recursive

func DoubleArray(arr *[]int, index int) []int {
	(*arr)[index] = (*arr)[index] * 2
	if index == len(*arr)-1 {
		return *arr
	}
	return DoubleArray(arr, index+1)
}

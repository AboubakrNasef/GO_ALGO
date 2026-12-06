package recursive

func StringAnagram(s string) []string {
	if len(s) == 0 {
		return []string{""}
	}
	collection := map[string]bool{}

	substrings := StringAnagram(s[1:])
	for _, substring := range substrings {
		for i := 0; i <= len(substring); i++ {
			newString := substring[:i] + string(s[0]) + substring[i:]
			collection[newString] = true
		}

	}
	result := []string{}
	for str := range collection {
		result = append(result, str)
	}
	return result
}

func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	coll := make(map[rune]int, len(s))

	for _, str := range s {
		coll[str] += 1
	}

	for _, str := range t {
		if coll[str] == 0 {
			return false
		}

		coll[str] -= 1
		if coll[str] == 0 {
			delete(coll, str)
		}
	}

	return len(coll) == 0
}
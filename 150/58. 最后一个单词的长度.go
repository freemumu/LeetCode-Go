package _50

func lengthOfLastWord(s string) int {
	l := len(s)
	index := l - 1
	for ; s[index] == ' '; index-- {
	}

	res := 0
	for ; index >= 0 && s[index] != ' '; index-- {
		res++
	}
	return res
}

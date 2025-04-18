package _50

func romanToInt(s string) int {
	sum := 0
	m := map[byte]int{
		'I': 1, 'V': 5, 'X': 10, 'L': 50, 'C': 100, 'D': 500, 'M': 1000,
	}
	for i := 0; i < len(s)-1; i++ {
		if m[s[i]] < m[s[i+1]] {
			sum -= m[s[i]]
		} else {
			sum += m[s[i]]
		}
	}
	sum += m[s[len(s)-1]]
	return sum
}

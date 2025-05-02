package _50

func intToRoman(num int) string {
	var res string

	key := map[int]string{
		1: "I", 5: "V", 10: "X", 50: "L", 100: "C", 500: "D", 1000: "M",
	}
	m := map[int][]int{
		1:  {1},
		2:  {1, 1},
		3:  {1, 1, 1},
		4:  {1, 5},
		5:  {5},
		6:  {5, 1},
		7:  {5, 1, 1},
		8:  {5, 1, 1, 1},
		9:  {1, 10},
		10: {10},
	}

	base := 1
	for num != 0 {
		cur := num % 10

		if v, ok := m[cur]; ok {
			var tmp string
			for _, vv := range v {
				vv = vv * base
				tmp = tmp + key[vv]
			}
			res = tmp + res
		}
		base *= 10
		num /= 10
	}
	return res
}

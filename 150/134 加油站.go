package _50

func canCompleteCircuit(gas []int, cost []int) int {
	// gas[i] - cost[i]
	for i := 0; i < len(gas); i++ {
		gas[i] = gas[i] - cost[i]
	}
	if len(gas) == 1 && gas[0] >= 0 {
		return 0
	}
	// 从第一个正数开始遍历
	for i := 0; i < len(gas); i++ {
		if gas[i] > 0 {

			// 计算sum是否大于零
			sum := 0
			var j int
			for j = i + 1; j != i; j = (j + 1) % len(gas) {
				sum += gas[(j-1+len(gas))%len(gas)]
				if sum < 0 {
					break
				}
				//fmt.Printf("i=%v, j = %v, sum=%v\n", i, j, sum)
			}

			// 最后一个加油站的耗油
			if j == i && sum+gas[(j-1+len(gas))%len(gas)] >= 0 {
				return i
			}
		}
	}
	return -1
}

func canCompleteCircuit2(gas []int, cost []int) int {
	beginIndex := 0
	balance := 0
	i := 0
	cnt := 0 // 中断次数
	for {
		balance += gas[i] - cost[i]
		// 如果余量不足，则从此开始新一次循环
		if balance < 0 {
			balance = 0
			cnt++
			if cnt == len(gas) {
				return -1
			}

			//  加油站不够走第一步
			if i-beginIndex == 0 {
				i = (i + 1) % len(gas)
			}
			beginIndex = i
			continue
		}
		i = (i + 1) % len(gas)
		if i == beginIndex {
			return beginIndex
		}
	}
}
func canCompleteCircuit3(gas []int, cost []int) int {
	/*
		for i
			for j = i
				if gasSum < costSum
					break

				step 计步

			step完整一周 结束
			更新 i = i + step

		return -1
	*/
	for i := 0; i < len(gas); {
		gasSum, costSum, step := 0, 0, 0
		for j := i; step < len(gas); j = (j + 1) % len(gas) {
			gasSum += gas[j]
			costSum += cost[j]
			if gasSum < costSum {
				break
			}
			step++
		}
		if step == len(gas) {
			return i
		}
		i += (step + 1)
	}
	return -1
}

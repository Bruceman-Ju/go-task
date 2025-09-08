package task

import "fmt"

// Task5 对比完 deepseek 的思路后，我发现，我的抽象能力还是不够啊。陷入问题本身的的数学陷阱中了。
func Task5() {
	fmt.Println("作业5：加一")
	numArray := []int{9, 9, 8}
	fmt.Println("输入：", numArray)
	fmt.Println("输出：", bigIntegerAddOne(numArray))
	fmt.Println("deepseek 输出", bigIntegerAddOneByDeepseek(numArray))
}

func bigIntegerAddOne(numArray []int) []int {

	if len(numArray) == 0 {
		return []int{}
	}

	target := make([]int, len(numArray), len(numArray)+1)
	carry := 0

	for i := len(numArray) - 1; i >= 0; i-- {
		if i == len(numArray)-1 {
			if numArray[i] != 9 {
				target[i] = numArray[i] + 1
				continue
			} else {
				target[i] = 0
				carry = 1
			}
		}
		if numArray[i]+carry > 9 {
			target[i] = 0
			carry = 1
		} else {
			target[i] = numArray[i] + carry
			carry = 0
		}
	}
	if target[0] == 0 {
		target = append([]int{carry}, target...)
	}
	return target
}

func bigIntegerAddOneByDeepseek(digits []int) []int {
	n := len(digits)

	// 从最后一位开始处理
	for i := n - 1; i >= 0; i-- {
		// 当前位加1
		digits[i]++

		// 如果加1后小于10，没有进位，直接返回
		if digits[i] < 10 {
			return digits
		}

		// 如果加1后等于10，当前位设为0，进位到前一位
		digits[i] = 0
	}

	// 如果所有位都处理完还有进位，需要在数组最前面添加1
	return append([]int{1}, digits...)
}

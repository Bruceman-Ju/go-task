package task

import (
	"fmt"
)

func Task1() {
	fmt.Println("作业1：只出现一次的数字")
	nums := []int{2, 2, 3, 4, 1, 1, 3}
	fmt.Println("输入：", nums)
	fmt.Println("输出：", singleNumber(nums))
	fmt.Println("deepseek 输出", singleNumberByDeepseek(nums))
}

func singleNumberByDeepseek(nums []int) int {
	var result int
	for _, num := range nums {
		result ^= num
	}
	return result
}

func singleNumber(nums []int) int {
	if 0 == len(nums) {
		return 0
	}
	numMap := make(map[int]int, len(nums))
	for _, num := range nums {
		if _, ok := numMap[num]; ok {
			delete(numMap, num)
		} else {
			numMap[num] = num
		}
	}
	var target int
	for k, _ := range numMap {
		target = k
	}
	return target
}

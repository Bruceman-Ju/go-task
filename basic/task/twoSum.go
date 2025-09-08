package task

import "fmt"

func Task8() {
	fmt.Println("作业8：两数之和")
	nums := []int{2, 7, 11, 15}
	target := 18
	fmt.Println("输入：", nums, "目标值", target)
	fmt.Println("输出：", twoSum(nums, target))
	fmt.Println("输出：", twoSumImprove(nums, target))
	fmt.Println("deepseek 输出", twoSumByDeepseek(nums, target))
}

func twoSum(numArray []int, target int) []int {

	var result []int

	for i := 0; i < len(numArray)-1; i++ {
		for j := 1; j < len(numArray); j++ {
			if numArray[i]+numArray[j] == target {
				result = append(result, i, j)
				return result
			}
		}
	}
	return result
}

func twoSumImprove(numArray []int, target int) []int {

	var result []int

	numMap := make(map[int]int, len(numArray))

	for index, num := range numArray {
		numMap[target-num] = index
	}

	for j, num := range numArray {
		if _, ok := numMap[num]; ok {
			result = append(result, j, numMap[num])
			return result
		}
	}

	return result
}

func twoSumByDeepseek(nums []int, target int) []int {
	// 创建一个 map 用于存储数字及其对应的索引。
	// key: 数组中的数字, value: 该数字的索引
	numMap := make(map[int]int, len(nums)) // 建议初始化容量以提升少许性能[4](@ref)

	// 遍历数组 nums
	for i, num := range nums {
		// 计算当前数字所需的"补数"
		complement := target - num
		// 检查补数是否已经存在于 map 中
		if j, found := numMap[complement]; found {
			// 如果找到，返回补数的索引和当前索引
			return []int{j, i}
		}
		// 将当前数字及其索引存入 map，以便后续查找
		numMap[num] = i
	}
	return nil
}

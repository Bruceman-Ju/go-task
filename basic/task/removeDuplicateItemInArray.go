package task

import "fmt"

func Task6() {
	fmt.Println("作业6：删除有序数组中的重复项")
	numArray := []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}
	numRune := numArray[0:]
	fmt.Println("输入：", numRune)
	fmt.Println("输出：", removeDuplicateItemInArray(numRune))
	fmt.Println("deepseek 输出", removeDuplicateItemInArrayByDeepseek(numArray))
}

func removeDuplicateItemInArray(numArray []int) int {

	if len(numArray) == 0 {
		return 0
	}

	duplicateItem := numArray[0]

	for i := 1; i < len(numArray); i++ {
		if numArray[i] == duplicateItem {
			numArray = append(numArray[:i], numArray[i+1:]...)
			i--
		}
		duplicateItem = numArray[i]

	}

	return len(numArray)
}

func removeDuplicateItemInArrayByDeepseek(nums []int) int {
	n := len(nums)
	// 处理空数组的情况
	if n == 0 {
		return 0
	}
	// 初始化慢指针，从第一个元素开始（它肯定是唯一的）
	slow := 0
	// 快指针从第二个元素开始遍历
	for fast := 1; fast < n; fast++ {
		// 如果发现不重复的元素
		if nums[fast] != nums[slow] {
			slow++                  // 慢指针前进
			nums[slow] = nums[fast] // 将新的唯一元素赋值到慢指针位置
		}
	}
	// 返回唯一元素的个数，为慢指针索引 + 1
	return slow + 1
}

package task

import "fmt"

func Task2() {
	fmt.Println("作业2：回文数")
	num := 121
	fmt.Println("输入：", num)
	fmt.Println("输出：", isPalindrome(num))
	fmt.Println("deepseek 输出", isPalindromeByDeepseek(num))
}

func isPalindrome(num int) bool {

	if num < 0 {
		return false
	}

	var temp = num
	target := 0

	for i := 0; true; i++ {
		target = target*10 + num%10
		num = num / 10
		if 0 == num {
			break
		}
	}

	return temp == target
}

func isPalindromeByDeepseek(x int) bool {
	// 负数和以0结尾的非零数不是回文
	if x < 0 || (x%10 == 0 && x != 0) {
		return false
	}

	revertedNumber := 0
	for x > revertedNumber {
		revertedNumber = revertedNumber*10 + x%10
		x /= 10
	}

	// 当数字长度为奇数时，我们可以通过 revertedNumber/10 去除中间位
	return x == revertedNumber || x == revertedNumber/10
}

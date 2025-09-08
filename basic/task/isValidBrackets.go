package task

import "fmt"

func Task3() {
	fmt.Println("作业3：有效的括号")
	brackets := "()[]{}"
	fmt.Println("输入：", brackets)
	fmt.Println("输出：", isValidBrackets(brackets))
	fmt.Println("deepseek 输出：", isValidBracketsByDeepseek(brackets))
}

func isValidBrackets(brackets string) any {
	var stack []rune
	bracketsMap := map[rune]rune{
		')': '(',
		']': '[',
		'}': '{',
	}
	for _, item := range brackets {
		if left, ok := bracketsMap[item]; ok {
			if len(stack) == 0 || stack[len(stack)-1] != left {
				return false
			}
			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, item)
		}
	}
	return len(stack) == 0
}

func isValidBracketsByDeepseek(s string) bool {

	// 使用切片作为栈来存储左括号
	var stack []rune

	// 创建括号映射，便于快速查找匹配
	bracketMap := map[rune]rune{
		')': '(',
		'}': '{',
		']': '[',
	}

	// 遍历字符串中的每个字符
	for _, char := range s {
		// 如果是右括号
		if matchingLeft, isRight := bracketMap[char]; isRight {
			// 检查栈是否为空或栈顶元素不匹配
			if len(stack) == 0 || stack[len(stack)-1] != matchingLeft {
				return false
			}
			// 匹配成功，弹出栈顶元素
			stack = stack[:len(stack)-1]
		} else {
			// 是左括号，压入栈中
			stack = append(stack, char)
		}
	}

	// 如果栈为空，说明所有括号都匹配成功
	return len(stack) == 0
}

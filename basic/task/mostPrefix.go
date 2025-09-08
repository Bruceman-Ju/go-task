package task

import "fmt"

func Task4() {
	fmt.Println("作业4：最长公共前缀")
	strArray := []string{"flower", "flow", "flight"}
	fmt.Println("输入：", strArray)
	fmt.Println("输出：", mostPrefix(strArray))
	fmt.Println("deepseek 输出：", mostPrefixByDeepseek(strArray))
}

func mostPrefix(strArray []string) string {

	if len(strArray) == 0 {
		return ""
	}

	target := strArray[0]

	for _, item := range strArray {
		for j := 0; j < len(target); j++ {
			if j >= len(item) || target[j] != item[j] {
				target = target[:j]
				break
			}
		}
	}
	return target
}

func mostPrefixByDeepseek(strs []string) string {
	if len(strs) == 0 {
		return ""
	}

	// 遍历第一个字符串的每个字符
	for i := 0; i < len(strs[0]); i++ {
		c := strs[0][i]
		// 检查其他字符串在相同位置的字符是否匹配
		for j := 1; j < len(strs); j++ {
			if i >= len(strs[j]) || strs[j][i] != c {
				return strs[0][:i]
			}
		}
	}

	return strs[0]
}

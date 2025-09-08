package task

import (
	"fmt"
	"sort"
)

func Task7() {
	fmt.Println("作业7：合并区间")
	intervals := [][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}
	fmt.Println("输入：", intervals)
	fmt.Println("输出：", mergeSection(intervals))
}

func mergeSection(intervals [][]int) [][]int {

	if len(intervals) == 0 {
		return [][]int{}
	}
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	var result [][]int
	currentInterval := intervals[0]

	for i := 1; i < len(intervals); i++ {
		nextInterval := intervals[i]
		if currentInterval[1] >= nextInterval[0] {
			if nextInterval[1] > currentInterval[1] {
				currentInterval[1] = nextInterval[1]
			}
		} else {
			result = append(result, currentInterval)
			currentInterval = nextInterval
		}
	}
	result = append(result, currentInterval)
	return result
}

func mergeSectionByDeepseek(numArray [][]int) [][]int {
	return nil
}

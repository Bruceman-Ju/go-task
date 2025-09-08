package task

import "fmt"

func PointerTask() {

	// 编写一个Go程序，定义一个函数，该函数接收一个整数指针作为参数，在函数内部将该指针指向的值增加10，
	// 然后在主函数中调用该函数并输出修改后的值。
	fmt.Println("作业1：指针")
	num := 10
	addTenByValue(num)
	fmt.Println(num)
	addTenByPointer(&num)
	fmt.Println(num)

	nums := []int{1, 2, 3, 4, 5}
	multiplyBy2(&nums)
	fmt.Println(nums)
}

func addTenByPointer(num *int) {
	*num += 10
}

func addTenByValue(num int) {
	num += 10
}

// 实现一个函数，接收一个整数切片的指针，将切片中的每个元素乘以2。
func multiplyBy2(nums *[]int) {

	for _, item := range *nums {
		*nums = append(*nums, item*2)
	}
	*nums = (*nums)[len(*nums)/2:]
}

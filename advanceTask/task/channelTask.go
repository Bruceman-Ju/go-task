package task

import (
	"fmt"
	"time"
)

// 题目1
func produceData(ch chan<- []int) {
	defer close(ch)
	fmt.Println("生产数据")
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	ch <- nums
}

func receiveData(ch <-chan []int) {
	nums := <-ch

	fmt.Println("收到数据")

	for _, num := range nums {
		fmt.Println(num)
	}
}

// 题目2

func channelTaskWithBuffer() {
	chWithBuffer := make(chan int, 10)

	go func() {
		defer close(chWithBuffer)
		for i := 1; i < 101; i++ {
			time.Sleep(1 * time.Second / 2)
			chWithBuffer <- i
		}
	}()
	for i := 1; i < 11; i++ {
		fmt.Println(<-chWithBuffer)
	}
}

func ChannelTaskShow() {
	// 编写一个程序，使用通道实现两个协程之间的通信。一个协程生成从1到10的整数，并将这些整数发送到通道中，
	// 另一个协程从通道中接收这些整数并打印出来。
	ch := make(chan []int)
	go produceData(ch)
	receiveData(ch)

	// 实现一个带有缓冲的通道，生产者协程向通道中发送100个整数，消费者协程从通道中接收这些整数并打印。
	channelTaskWithBuffer()
}

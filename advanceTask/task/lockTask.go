package task

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type counter struct {
	value int
	lock  sync.Mutex
}

func (c *counter) increase() {
	c.lock.Lock()
	defer c.lock.Unlock()
	c.value++
}

func (c *counter) getValue() int {
	c.lock.Lock()
	defer c.lock.Unlock()
	return c.value
}

func lockDemo() {
	counter := new(counter)
	for i := 0; i < 10; i++ {
		go func() {
			for j := 0; j < 1000; j++ {
				counter.increase()
			}
		}()
	}

	// 休眠20秒等待所有协程结束
	time.Sleep(20 * time.Second)

	fmt.Println(counter.getValue())
}

func lockDemoByDeepseek() {
	counter := new(counter)
	fmt.Println("锁实现")
	// 类似 java 体系的 CountDownLatch
	group := sync.WaitGroup{}

	for i := 0; i < 10; i++ {
		group.Add(1)
		go func(id int) {
			defer group.Done()
			for j := 0; j < 1000; j++ {
				counter.increase()
			}
			fmt.Printf("协程 %d 完成\n", id)
		}(i)
	}
	// 阻塞等待所有协程结束
	group.Wait()
	fmt.Println("最终结果", counter.getValue())
}

func lockDemoWithAtomic() {
	var atomicCounter int32
	group := sync.WaitGroup{}
	for i := 0; i < 10; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for j := 0; j < 1000; j++ {
				atomic.AddInt32(&atomicCounter, 1)
			}
		}()
	}
	group.Wait()
	fmt.Println("最终结果", atomicCounter)
}

func LockTask() {
	// 编写一个程序，使用 sync.Mutex 来保护一个共享的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，
	// 最后输出计数器的值。
	lockDemo()
	lockDemoByDeepseek()

	// 使用原子操作（ sync/atomic 包）实现一个无锁的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，
	// 最后输出计数器的值。
	lockDemoWithAtomic()
}

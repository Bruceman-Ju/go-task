package task

import (
	"fmt"
	"math/rand"
	"strconv"
	"time"
)

// 1. 创建一个任务列表
// 2. 创建一个任务执行器
// 3. 收集结果和错误

// 任务执行器
type schedulerTask struct {
	tasks []task
}

// 任务
type task struct {
	name     string
	function func(ch chan time.Duration)
}

// 执行任务
func (st *schedulerTask) exeSync() {
	lastTimeArray := make([]chan time.Duration, len(st.tasks))

	for i := 0; i < len(st.tasks); i++ {
		lastTimeArray[i] = make(chan time.Duration)
		go func() {
			go st.tasks[i].function(lastTimeArray[i])
		}()
	}
	fmt.Println("-----------------------")
	for i := 0; i < len(st.tasks); i++ {
		fmt.Println("任务", st.tasks[i].name, "持续时间", <-lastTimeArray[i])
	}
}

// Demo 初始化并启动任务
func Demo() {
	var tasks []task
	taskNum := 10
	var testMap = make(map[string]time.Duration, 10)
	for i := 1; i <= taskNum; i++ {
		tasks = append(tasks, task{name: "任务" + strconv.Itoa(i), function: func(ch chan time.Duration) {
			defer close(ch)
			duration := time.Duration(rand.Intn(i)) * time.Second
			testMap["任务"+strconv.Itoa(i)] = duration
			time.Sleep(duration)
			ch <- duration
		},
		})
	}
	sch := schedulerTask{tasks: tasks}
	sch.exeSync()
	// map 结合代表着初始化 task 时的耗时，用来和运行后收集到的输出进行对比
	for k, v := range testMap {
		fmt.Printf("任务%s耗时%s\n", k, v)
	}
	fmt.Println("所有任务完成")
}

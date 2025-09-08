package task

import (
	"fmt"
	"time"
)

func ShowOddAndEvenNumber() {

	go oddNumber()
	go evenNumber()

	time.Sleep(6 * time.Second)

}

func oddNumber() {
	for i := 1; i < 11; i++ {
		if i%2 == 0 {
			continue
		} else {
			time.Sleep(1 * time.Second)
			fmt.Println(i)
		}
	}
}

func evenNumber() {
	for i := 1; i < 11; i++ {
		if i%2 != 0 {
			continue
		} else {
			time.Sleep(1 * time.Second)
			fmt.Println(i)
		}
	}
}

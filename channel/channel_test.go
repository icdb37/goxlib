package channel

import (
	"fmt"
	"testing"
	"time"
)

func TestChannel(t *testing.T) {
	ch := make(chan int)
	i := 0
	go func() {
		for i := 100; i < 110; i++ {
			ch <- i
		}
	}()
	for {
		select {
		case num := <-ch:
			fmt.Println("receive_1:", num)
		case num := <-ch:
			fmt.Println("receive_2:", num)
		case ch <- i:
			fmt.Println("send:", i)
			i++
			time.Sleep(time.Second)
		}
	}
}

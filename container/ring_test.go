package container

import (
	"container/ring"
	"fmt"
	"testing"
)

func TestRing(t *testing.T) {
	q := ring.Ring{Value: 666}
	for i := 0; i < 10; i++ {
		q.Link(&ring.Ring{
			Value: i,
		})
	}
	x := q.Unlink(3)
	q.Do(func(v any) {
		fmt.Print(v, " ")
	})
	fmt.Println() // 当前环的元素：666 6 5 4 3 2 1 0
	x.Do(func(v any) {
		fmt.Print(v, " ")
	})
	fmt.Println() // Unlink的3个元素：9 8 7
}

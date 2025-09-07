package container

import (
	"container/list"
	"fmt"
	"testing"
)

func TestList(t *testing.T) {
	l := list.New()
	e2 := l.PushBack(2)
	e3 := l.PushBack(3)
	e1 := l.PushFront(1)
	l.InsertBefore(0, e1)
	l.InsertAfter(4, e3)
	l.InsertBefore(1.9, e2)
	l.InsertAfter(2.1, e2)
	for i, size := 0, l.Len(); i < size; i++ {
		b := l.Back()
		fmt.Print(b.Value, " ")
		l.Remove(b)
	}
	fmt.Println()
}

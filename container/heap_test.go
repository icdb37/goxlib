package container

import (
	"container/heap"
	"fmt"
	"testing"
)

type he struct {
	data []int
}

func (h *he) Len() int           { return len(h.data) }
func (h *he) Less(i, j int) bool { return h.data[i] < h.data[j] }
func (h *he) Swap(i, j int)      { h.data[i], h.data[j] = h.data[j], h.data[i] }
func (h *he) Push(x any)         { h.data = append(h.data, x.(int)) }
func (h *he) Pop() any           { e := h.data[len(h.data)-1]; h.data = h.data[:len(h.data)-1]; return e }

func TestHeap(t *testing.T) {
	vs := &he{
		data: []int{3, 2, 1, 4, 5, 6, 9, 8, 7, 0},
	}
	heap.Init(vs)
	heap.Push(vs, 4)
	vs.data[5] = vs.data[5] * 10
	heap.Fix(vs, 5)
	t.Log(vs.data)
	for i, size := 0, vs.Len(); i < size; i++ {
		fmt.Println(heap.Pop(vs))
	}
}

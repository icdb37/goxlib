package syncx

import (
	"fmt"
	"testing"
)

func getSlice(n int) []int {
	s := []int{}
	for i := 0; i < n; i++ {
		s = append(s, i)
	}
	return s
}

func TestSyncx(t *testing.T) {
	s := getSlice(6)
	s1 := s[1:3:3]
	fmt.Println(s1, len(s1), cap(s1)) // [1 2] 2 3
	s1 = append(s1, 0)
	fmt.Println(s, len(s1), cap(s1)) //[1 2 0 4 5 6] 3 3

}

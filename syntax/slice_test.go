package syntax

import (
	"fmt"
	"testing"
)

func TestSlice(t *testing.T) {
	s := "abcdefg"
	b := []byte(s)
	fmt.Println(&s, &(b[0]))
}

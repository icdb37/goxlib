package syntax

import (
	"fmt"
	"testing"
)

type mkey struct {
	k1 int
	k2 string
}

func TestMap1(t *testing.T) {
	m1 := map[mkey]int{
		{1, "a"}: 10,
		{1, "a"}: 11, //虽然key重复了，最后结果是下面的值覆盖上面的值
		{2, "b"}: 20,
	}
	m2 := map[string]string{
		"a": "10",
		// "a": "11", // 编译期错误
		"b": "20",
	}
	fmt.Println(m1, m2)
	fmt.Println(m1[mkey{k1: 2, k2: "b"}])
}

func TestMap2(t *testing.T) {
	m := map[float64]float64{}
	x := 0.0
	m[x] = x
	x /= x // x变成了NaN
	m[x] = x
	fmt.Println(m) // map[NaN:NaN 0:0]
	for k := range m {
		delete(m, k)
	}
	fmt.Println(m) // map[NaN:NaN]
	clear(m)
	fmt.Println(m) // map[]
}

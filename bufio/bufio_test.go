package bufio

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestBufio(t *testing.T) {
	scanner := bufio.NewScanner(strings.NewReader("你好   bbbbbb 编程 \n\neeeeeee,fff.ggg\rhhh"))
	scanner.Split(func(data []byte, atEOF bool) (advance int, token []byte, err error) {
		return bufio.ScanWords(data, atEOF)
	})
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		fmt.Println(lineNum, ":", scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "scanner line failed", err)
	}
}

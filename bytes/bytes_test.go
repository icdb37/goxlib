package bytes

import (
	"context"
	"fmt"
	"testing"
)

func TestIndex(t *testing.T) {
	bgCtx := context.Background()
	ctx, cancel := context.WithCancel(bgCtx)
	defer cancel()
	fmt.Println(ctx)
}

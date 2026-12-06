package session

import (
	"fmt"
	"sync/atomic"
)

var counter atomic.Uint64

func NewID() string { return fmt.Sprintf("session-%d", counter.Add(1)) }

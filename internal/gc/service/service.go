package service

import (
	"runtime/debug"
	"sync"
)

type Controller struct {
	mu      sync.RWMutex
	percent int
}

func NewController(initial int) *Controller {
	_ = debug.SetGCPercent(initial)

	return &Controller{
		percent: initial,
	}
}

func (c *Controller) SetPercent(p int) int {
	c.mu.Lock()
	defer c.mu.Unlock()

	old := debug.SetGCPercent(p)
	c.percent = p
	return old
}

func (c *Controller) GetPercent() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.percent
}

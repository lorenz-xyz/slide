package shared

import (
	"errors"
	"sync"
)

const (
	Width  = 16
	Height = 10
)

type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type World struct {
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Player Point  `json:"player"`
	Tick   uint64 `json:"tick"`
}

var ErrOutOfBounds = errors.New("position is outside the world")

type Engine struct {
	mu    sync.RWMutex
	world World
}

func New() *Engine {
	return &Engine{world: World{
		Width: Width, Height: Height,
		Player: Point{X: Width / 2, Y: Height / 2},
	}}
}

func (e *Engine) Snapshot() World {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.world
}

func (e *Engine) Move(dx, dy int) (World, error) {
	if (dx == 0) == (dy == 0) || dx < -1 || dx > 1 || dy < -1 || dy > 1 {
		return e.Snapshot(), errors.New("move must be one cardinal step")
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	next := Point{X: e.world.Player.X + dx, Y: e.world.Player.Y + dy}
	if next.X < 0 || next.X >= e.world.Width || next.Y < 0 || next.Y >= e.world.Height {
		return e.world, ErrOutOfBounds
	}
	e.world.Player = next
	e.world.Tick++
	return e.world, nil
}

package schmubble

import "github.com/SoWieMarkus/schmubble/core/tiles"

type Player interface {
	GetID() int64
	IsBot() bool
	GetRack() tiles.Rack
	SetRack(rack tiles.Rack)
	Ready() bool
	HasForfeited() bool
	SetForfeited()
	SetTurnOrder(order int)
	GetTurnOrder() int
	GetScore() int
	AddScore(points int)
}

// Implementation of the Player interface. Mainly for testing purposes.
type player struct {
	ID        int64
	rack      tiles.Rack
	ready     bool
	forfeited bool
	turnOrder int
	score     int
	isBot     bool
}

func (p *player) GetID() int64 {
	return p.ID
}

func (p *player) IsBot() bool {
	return p.isBot
}

func (p *player) GetRack() tiles.Rack {
	return p.rack
}

func (p *player) SetRack(rack tiles.Rack) {
	p.rack = rack
}

func (p *player) Ready() bool {
	return p.ready
}

func (p *player) SetReady(ready bool) {
	p.ready = ready
}

func (p *player) SetTurnOrder(order int) {
	p.turnOrder = order
}

func (p *player) GetTurnOrder() int {
	return p.turnOrder
}

func (p *player) SetForfeited() {
	p.forfeited = true
}

func (p *player) HasForfeited() bool {
	return p.forfeited
}

func (p *player) AddScore(points int) {
	p.score += points
}

func (p *player) GetScore() int {
	return p.score
}

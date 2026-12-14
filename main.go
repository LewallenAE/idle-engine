package main

import (
	"fmt"
)

type player struct {
	ID         int
	Username   string
	Level      int
	Health     int
	Gold       int
	Experience int
	Online     bool
}

func (p *player) AddGold(amount int) {
	if amount < 0 {
		return
	}
	p.Gold += amount
}

func (p *player) TakeDamage(amount int) {
	if amount < 0 {
		return
	}
	p.Health -= amount
	if p.Health < 0 {
		p.Health = 0
	}
}

func (p *player) Heal(amount int) {
	if amount < 0 {
		return
	} else if p.Health == 0 {
		return
	}
	p.Health += amount
	if p.Health > 100 {
		p.Health = 100
	}
}

func main() {

	p := player{
		ID:       1,
		Username: "Anthony",
		Level:    1,
		Health:   100,
		Online:   true,
	}

	fmt.Println("1", p)

	p.TakeDamage(30)
	fmt.Println(p)

	p.Heal(50)
	fmt.Println(p)

	p.TakeDamage(40)
	fmt.Println(p)

	p.TakeDamage(-20)
	fmt.Println(p)

	p.TakeDamage(1000)
	fmt.Println(p)

	p.Heal(2000)
	fmt.Println("P is dead,cannot heal", p)

	p.Health = 50
	p.Heal(-50)
	fmt.Println(p)

	p.AddGold(20)
	fmt.Println(p)
	p.AddGold(-30)
	fmt.Println(p)

}

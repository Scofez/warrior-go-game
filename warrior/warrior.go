package warrior

import "math/rand/v2"

type Warrior struct {
	health   int
	name     string
	strength int
	level    int
}

func NewWarrior(name string) *Warrior {
	return &Warrior{
		health:   100,
		name:     name,
		strength: 10,
		level:    1,
	}
}

func (w *Warrior) InflictDamage(w2 *Warrior) {
	w2.health -= (rand.IntN(w.strength) + w.strength/2)
}

func (w *Warrior) IsAlive() bool {
	return w.health > 0
}

func (warrior *Warrior) LevelUp() {
	warrior.level++
	warrior.strength += 5
	warrior.health += 100 + 20*warrior.level
}

func (w *Warrior) GetHealth() int {
	return w.health
}

func (w *Warrior) GetName() string {
	return w.name
}

func (w *Warrior) GetStrength() int {
	return w.strength
}

func (w *Warrior) GetLevel() int {
	return w.level
}

func (w *Warrior) PrintStats() {
	println("Warrior Stats:")
	println("Name:", w.name)
	println("Health:", w.health)
	println("Strength:", w.strength)
	println("Level:", w.level)
}

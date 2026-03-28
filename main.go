package main

import (
	"fmt"
	"math/rand/v2"
	"test_project/warrior"
	"time"
)

func announceWinner(warrior *warrior.Warrior) {

	fmt.Printf("%s is the winner!\n", warrior.GetName())
	warrior.LevelUp()
	fmt.Printf("%s leveled up! New level: %d\n", warrior.GetName(), warrior.GetLevel())
	fmt.Printf("%s's new stats:\n", warrior.GetName())
	warrior.PrintStats()
}
func main() {
	var warrior1Name, warrior2Name string
	fmt.Print("Welcome to the Warrior Battle Simulator!\n")
	fmt.Printf("Enter the first Warrior's name: ")
	fmt.Scanf("%s", &warrior1Name)
	warrior1 := warrior.NewWarrior(warrior1Name)
	fmt.Printf("Enter the second Warrior's name: ")
	fmt.Scanf("%s", &warrior2Name)
	warrior2 := warrior.NewWarrior(warrior2Name)

	fmt.Printf("Let the battle begin! %s vs %s\n", warrior1.GetName(), warrior2.GetName())

	for warrior1.IsAlive() && warrior2.IsAlive() {
		time.Sleep(1 * time.Second)
		random := rand.IntN(2)
		if random == 0 {
			fmt.Printf("%s attacks %s!\n", warrior1.GetName(), warrior2.GetName())
			warrior1.InflictDamage(warrior2)
			fmt.Printf("%s's new health is %d\n", warrior2.GetName(), warrior2.GetHealth())
		} else {
			fmt.Printf("%s attacks %s!\n", warrior2.GetName(), warrior1.GetName())
			warrior2.InflictDamage(warrior1)
			fmt.Printf("%s's new health is %d\n", warrior1.GetName(), warrior1.GetHealth())
		}
	}

	if !warrior1.IsAlive() {
		fmt.Printf("%s has been slain!\n", warrior1.GetName())
		announceWinner(warrior2)
	} else {
		fmt.Printf("%s has been slain!\n", warrior2.GetName())
		announceWinner(warrior1)
	}

}

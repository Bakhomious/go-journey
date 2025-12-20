package main

import (
	"beginnerGo/5_exercise/exercise"
)

func main() {
	sword := exercise.Item{Name: "Sword", Type: "Weapon"}
	items := []exercise.Item{sword}
	player := exercise.Player{Name: "Wick", Inventory: items}
	player.Pprint()

	health := exercise.Item{Name: "Potion", Type: "Heal"}
	player.PickUpItem(health)
	player.Pprint()

	player.DropItem("Sword")
	player.Pprint()

	player.UseItem("Potion")
	player.Pprint()

	player.UseItem("Potion")
	player.DropItem("Sword")
}

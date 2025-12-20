package exercise

import (
	"fmt"
)

type Item struct {
	Name string
	Type string
}

type Player struct {
	Name      string
	Inventory []Item
}

func (p *Player) PickUpItem(item Item) {
	p.Inventory = append(p.Inventory, item)
	fmt.Printf("%s picked up %s.\n", p.Name, item.Name)
}

func (p *Player) DropItem(itemName string) (dropped bool) {
	for index, item := range p.Inventory {
		if item.Name == itemName {
			p.Inventory = append(p.Inventory[:index], p.Inventory[index+1:]...)
			fmt.Printf("%s dropped %s.\n", p.Name, itemName)
			return true
		}
	}
	fmt.Printf("%s is not in %s's inventory\n", itemName, p.Name)
	return false
}

func (p *Player) UseItem(itemName string) {
	switch itemName {
	case "Sword":
		fmt.Println("Attack!")
	case "Potion":
		dropped := p.DropItem(itemName)
		if dropped {
			fmt.Println("Heal")
		} else {
			fmt.Println("You don't have the selected item")
		}
	}
}

func (p *Player) Pprint() {
	fmt.Printf("Player State: %+v\n", p)
}

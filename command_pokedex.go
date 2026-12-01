package main

import (
	"fmt"
	"maps"
	"slices"
)

func commandPokedex(c *config, args ...string) error {
	fmt.Println("Your Pokedex:")
	for _, pokemonName := range slices.Sorted(maps.Keys(c.Pokedex)) {
		fmt.Printf(" - %s\n", pokemonName)
	}
	return nil
}

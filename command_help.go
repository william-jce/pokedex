package main

import (
	"fmt"
	"maps"
	"slices"
)

func commandHelp(c *config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, key := range slices.Sorted(maps.Keys(cliCommands)) {
		fmt.Printf("%s: %s\n", cliCommands[key].name, cliCommands[key].description)
	}
	return nil
}

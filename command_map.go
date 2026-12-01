package main

import (
	"fmt"
)

func commandMap(c *config, args ...string) error {
	if c.Next == nil && c.Previous != nil {
		fmt.Println("You're on the last page")
		return nil
	}
	locations, err := c.PokeapiClient.GetLocationArea(c.Next)
	if err != nil {
		return err
	}

	c.Next = locations.Next
	c.Previous = locations.Previous

	for _, location := range locations.Results {
		fmt.Println(location.Name)
	}

	return nil
}

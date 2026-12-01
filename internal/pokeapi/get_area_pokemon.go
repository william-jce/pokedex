package pokeapi

import "fmt"

func (c Client) GetAreaPokemon(locationAreaName string) (AreaPokemonRes, error) {
	area, err := fetch[AreaPokemonRes](c, baseURL+"/location-area/"+locationAreaName)
	if err != nil {
		return AreaPokemonRes{}, fmt.Errorf("location area %q: %w", locationAreaName, err)
	}
	return area, nil
}

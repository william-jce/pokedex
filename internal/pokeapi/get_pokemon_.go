package pokeapi

import "fmt"

func (c Client) GetPokemon(pokemonName string) (PokemonRes, error) {
	pokemon, err := fetch[PokemonRes](c, baseURL+"/pokemon/"+pokemonName)
	if err != nil {
		return PokemonRes{}, fmt.Errorf("pokemon %q: %w", pokemonName, err)
	}
	return pokemon, nil
}

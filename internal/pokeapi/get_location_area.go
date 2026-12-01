package pokeapi

func (c Client) GetLocationArea(url *string) (LocationAreaRes, error) {
	pageURL := baseURL + "/location-area/"
	if url != nil {
		pageURL = *url
	}
	return fetch[LocationAreaRes](c, pageURL)
}

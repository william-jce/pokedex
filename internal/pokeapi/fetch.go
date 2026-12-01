package pokeapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

var ErrNotFound = errors.New("not found")

func fetch[T any](c Client, url string) (T, error) {
	var result T
	if data, ok := c.cache.Get(url); ok {
		err := json.Unmarshal(data, &result)
		return result, err
	}

	res, err := c.httpClient.Get(url)
	if err != nil {
		return result, err
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		return result, ErrNotFound
	}
	if res.StatusCode > 299 {
		return result, fmt.Errorf("response failed with status code %d", res.StatusCode)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return result, err
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return result, err
	}
	c.cache.Add(url, data)
	return result, nil
}

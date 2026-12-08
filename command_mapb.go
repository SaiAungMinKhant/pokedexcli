package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func commandMapB(cfg *config) error {
	if cfg.pokeRes.Previous == "" {
		return fmt.Errorf("No previous list yet!")
	}
	url := cfg.pokeRes.Previous + "?limit=20"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("location request failed: %s", res.Status)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	data := PokeResponse{}
	err = json.Unmarshal(body, &data)
	if err != nil {
		return err
	}
	cfg.pokeRes.Count = data.Count
	cfg.pokeRes.Next = data.Next
	cfg.pokeRes.Previous = data.Previous
	cfg.pokeRes.Results = data.Results

	for _, m := range cfg.pokeRes.Results {
		fmt.Println(m.Name)
	}

	return nil
}

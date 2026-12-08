package main

var commands = map[string]cliCommand{
	"exit": {
		name:        "exit",
		description: "Exit the Pokedex",
		callback:    commandExit,
	},
	"help": {
		name:        "help",
		description: "Displays a help message",
		callback:    commandHelp,
	},
	"map": {
		name:        "map",
		description: "List poke locations",
		callback:    commandMap,
	},
	"mapb": {
		name:        "mapb",
		description: "List previous poke locations",
		callback:    commandMapB,
	},
}

var startRes = PokeResponse{
	Count:    0,
	Next:     "https://pokeapi.co/api/v2/location-area/?limit=20",
	Previous: "",
	Results:  []Map{},
}

type PokeResponse struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []Map  `json:"results"`
}

type Map struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

func main() {
	cfg := config{
		commands: commands,
		pokeRes:  &startRes,
	}
	startRepl(&cfg)
}

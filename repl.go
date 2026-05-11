package main

import (
	"strings"
	"os"
	"fmt"
	"github.com/Ellie-liz/pokedexcli/internal/pokecache"
	"time"
	"math/rand"
)

type cliCommand struct {
	name 		string
	description string
	callback 	func(*config, string) error
}

type config struct {
	next 	 any
	previous any
}

var configs config
var pokeCache *pokecache.Cache
var pokedex map[string]Pokemon

func makePokeCache() {
	pokeCache = pokecache.NewCache(10 * time.Second)
}

func makePokedex() {
	pokedex = make(map[string]Pokemon)
}

func getCommands() map[string]cliCommand {
	cliCommands := map[string]cliCommand{
		"exit": {
			name: 		 "exit",
			description: "Exit the Pokedex",
			callback: 	 commandExit,
		},
		"help": {
			name: 		 "help",
			description: "Displays a help message",
			callback: 	 commandHelp,
		},
		"map": {
			name: 		 "map",
			description: "Displays the next 20 locations",
			callback: 	 commandMap,
		},
		"mapb": {
			name: 		 "mapb",
			description: "Displays the previous 20 locations",
			callback:	 commandMapB,
		},
		"explore": {
			name:		 "explore <location-area>",
			description: "Displays a list of pokemon in location area",
			callback:	 commandExplore,
		},
		"catch": {
			name:		 "catch <pokemon>",
			description: "Attempts to catch a pokemon",
			callback:	 commandCatch,
		},
		"inspect": {
			name:		 "inspect <pokemon>",
			description: "Inspects a caught pokemon's info",
			callback:	 commandInspect,
		},
		"pokedex": {
			name:		 "pokedex",
			description: "Displays a list of caught pokemon in the pokedex",
			callback:	 commandPokedex,
		},
	}
	return cliCommands
}

func commandCall(c string, a string) error {
	cc := getCommands()
	if pokeCache == nil {
		makePokeCache()
	}
	if pokedex == nil {
		makePokedex()
	}
	i, ok := cc[c]
	if ok {
		err := i.callback(&configs, a)
		if err != nil {
			return err
		}
	} else {
		fmt.Print("Unknown command\n")
	}
	return nil
}


func cleanInput(text string) []string {
	textSlice := []string{}
	text = strings.ToLower(text)
	text = strings.Trim(text, " ")
	textSlice = strings.Split(text, " ")
	return textSlice
}

func commandExit(c *config, a string) error {
	fmt.Print("Closing the Pokedex... Goodbye!\n")
	os.Exit(0)
	return nil
}

func commandHelp(c *config, a string) error {
	cc := getCommands()
	fmt.Print("Welcome to the Pokedex!\nUsage:\n\n")

	for _, v := range cc {
		fmt.Printf("%s: %s\n", v.name, v.description)
	}
	return nil
}

func commandMap(c *config, a string) error {
	url := "https://pokeapi.co/api/v2/location-area/"
	var la LocationAreas
	var data []byte
	var gotData bool
	var err error
	if c.next != nil {
		url = c.next.(string)
	}

	_, ok := pokeCache.CacheEntries[url] //check if url is cached
	if ok {
		data, gotData= pokeCache.Get(url)
		if !gotData {
			return fmt.Errorf("Error: no data retrieved")
		}
	} else {
		data, err = getRawData(url)
		if err != nil {
			fmt.Println("Error")
			return err
		}
		pokeCache.Add(url, data)
	}
	la, err = getLocationAreas(data)
	if err != nil {
		return err
	}

	for _, result := range la.Results {
		fmt.Println(result.Name)
	}
	
	c.next = la.Next
	c.previous = la.Previous
	
	return nil
}

func commandMapB(c *config, a string) error {
	if c.previous != nil {
		url := c.previous.(string)
		var la LocationAreas
		var data []byte
		var gotData bool
		var err error

		_, ok := pokeCache.CacheEntries[url]
		if ok {
			data, gotData = pokeCache.Get(url)
			if !gotData {
				err := fmt.Errorf("Error: cache data not found")
				return err
			}
		} else {
			data, err = getRawData(url)
			if err != nil {
				fmt.Println("Error")
				return err
			}
			pokeCache.Add(url, data)
		}
	
		la, err = getLocationAreas(data)
		if err != nil {
			fmt.Println("Error")
			return err
		}
		for _, result := range la.Results {
			fmt.Println(result.Name)
		}
	
		c.next = la.Next
		c.previous = la.Previous
		
	} else {
		fmt.Println("You're on the first page")
	}
	return nil
}

func commandExplore(c *config, a string) error {
	url := "https://pokeapi.co/api/v2/location-area/" + a
	var lae LocationAreaEncounters
	var data []byte
	var gotData bool
	var err error

	_, ok := pokeCache.CacheEntries[url]
	if ok {
		data, gotData = pokeCache.Get(url)
		if !gotData {
			err := fmt.Errorf("Error: cache data not found")
			return err
		}
	} else {
		data, err = getRawData(url)
		if err != nil {
			fmt.Println("Error")
			return err
		}
		pokeCache.Add(url, data)
	}

	lae, err = getLocationAreaEncounters(data)
	if err != nil {
		fmt.Println("Error")
		return err
	}
	
	fmt.Printf("Exploring %s...\nFound Pokemon:\n", a)
	for _, encounters := range lae.PokemonEncounters {
		fmt.Printf("- %s\n", encounters.Pokemon.Name)
	}
	return nil
}

func commandCatch(c *config, a string) error {
	url := "https://pokeapi.co/api/v2/pokemon/" + a
	var pkmn Pokemon
	var data []byte
	var gotData bool
	var err error

	_, ok := pokeCache.CacheEntries[url]
	if ok {
		data, gotData = pokeCache.Get(url)
		if !gotData {
			err := fmt.Errorf("Error: cache data not found")
			return err
		}
	} else {
		data, err = getRawData(url)
		if err != nil {
			fmt.Println("Error")
			return err
		}
		pokeCache.Add(url, data)
	}

	pkmn, err = getPokemon(data)
	if err != nil {
		fmt.Println("Error")
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", a)
	result := rand.Intn(pkmn.BaseExperience)
	if result <= 103 {
		fmt.Printf("%s was caught!\n", a)
		_, registered := pokedex[pkmn.Name]
		if !registered {
			pokedex[pkmn.Name] = pkmn
		}
	} else {
		fmt.Printf("%s escaped!\n", a)
	}
	return nil
}

func commandInspect(c *config, a string) error {
	pkmn, ok := pokedex[a]
	if ok {
		fmt.Printf("Name: %s\nHeight: %d\nWeight: %d\n",
					 pkmn.Name,
					 pkmn.Height,
					 pkmn.Weight)
		fmt.Println("Stats:")
		for _, stat := range pkmn.Stats {
			fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Println("Types:")
		for _, typing := range pkmn.Types {
			fmt.Printf("  - %s\n", typing.Type.Name)
		}
	} else {
		fmt.Println("you have not caught that pokemon")
	}
	return nil
}

func commandPokedex(c *config, a string) error {
	fmt.Println("Your Pokedex:")
	for _, pkmn := range pokedex {
		fmt.Printf(" - %s\n", pkmn.Name)
	}
	return nil
}
package main 

import (
	"fmt"
	"bufio"
	"os"
	"strings"
	"github.com/smiley/pokedexcli/internal/pokeapi"
	"time"
	"math/rand"
)

type cliCommand struct {
	name 						 string
	description 		 string
	callback func(*config, ...string)  error
}

type config struct {
	client pokeapi.Client
	con_Next *string
	con_Previous *string
	pokedex map[string]pokeapi.Pokemons
}

func commandHelp(cfg *config, args ...string) error {
	commands := getCommands()
	fmt.Print("Welcome to the Pokedex!\n")
	fmt.Println("Usage:")
	for _,cmd := range commands {
		fmt.Printf("%s: %v\n", cmd.name, cmd.description)
	}
	return nil
}

func commandExit(cfg *config, args ...string) error {
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandMap(cfg *config, args ...string) error {
	location, err := cfg.client.ListLocation(cfg.con_Next)
	if err != nil {
		return err
	}
	cfg.con_Next = location.Next
	cfg.con_Previous = location.Previous

	for _,loc := range location.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandMapb(cfg *config, args ...string) error {
	location, err := cfg.client.ListLocation(cfg.con_Previous)
	if err != nil {
		return err
	}
	cfg.con_Next = location.Next
	cfg.con_Previous = location.Previous
	for _,loc := range location.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandExplore(cfg *config, args ...string) error { 
	location, err := cfg.client.Get_location(args[0])
	if err != nil {
		return err
	}
	fmt.Printf("Exploring %v...\n", args[0])
	fmt.Println("Found Pokemon:")
	for _, enc := range location.PokemonEncounters {
		fmt.Printf(" - %s\n", enc.Pokemon.Name)
	}
	return nil
}

func commandsCatch(cfg *config, args ...string) error {
	pokemon, err := cfg.client.Catch_pokemon(args[0])
	if err != nil {
		return err
	}
	random_num := rand.Intn(500)
	if random_num > pokemon.BaseExperience {
		fmt.Printf("Throwing a Pokeball at %s...\n", args[0])
		cfg.pokedex[pokemon.Name] = pokemon
		fmt.Printf("%s was caught\n", args[0])
	} else {
		fmt.Printf("Throwing a Pokeball at %s...\n", args[0])
		fmt.Printf("%s escaped!\n", args[0])
	}
	return nil
}

func commandInspect(cfg *config, args... string) error {
	pokemon, ok := cfg.pokedex[args[0]]
	if !ok {
		fmt.Println("you have not caught this pokemon")
	} else {
		fmt.Printf("Name: %s\n", pokemon.Name)
		fmt.Printf("Height: %v\n", pokemon.Height)
		fmt.Printf("Weight: %v\n", pokemon.Weight)
		fmt.Println("Stats:")
		for _,stat := range pokemon.Stats {
    	fmt.Printf("  -%s: %v\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Println("Types:")
		for _,typ := range pokemon.Types {
    	fmt.Printf(" - %s\n", typ.Type.Name)
		}
	}
	return nil
}

func commandPokedex(cfg *config, args... string) error {
	fmt.Println("Your Pokedex:")
	for _, pokemon := range cfg.pokedex {
		fmt.Printf(" - %s\n", pokemon.Name)
	}
	return nil
}


func getCommands() map[string]cliCommand{
	return map[string]cliCommand{
			"help": {
					name: "help",
					description: "Displays a help message",
					callback: commandHelp,
			},
			"exit": {
					name:        "exit",
					description: "Exit the Pokedex",
					callback:    commandExit,
			},
			"map": {
					name:        "map",
					description: "Get the location",
					callback:    commandMap,
			},
			"mapb": {
					name:        "mapb",
					description: "Get the location backwards",
					callback:    commandMapb,
			},
			"explore": {
					name:        "explore",
					description: "explore the area",
					callback:    commandExplore,
			},
			"catch": {
					name:        "catch",
					description: "catch the pokemon",
					callback:    commandsCatch,
			},
			"inspect": {
					name:        "inspect",
					description: "inspect the pokemon",
					callback:    commandInspect,
			},
			"pokedex": {
					name:        "pokedex",
					description: "inspect your pokemons",
					callback:    commandPokedex,
			},
	}
}


func main() {
	cfg := &config{
		client: pokeapi.NewClient(5 * time.Second),
		pokedex: make(map[string]pokeapi.Pokemons),
	}
	commands := getCommands()
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		clean_input := strings.Fields(strings.ToLower(input))
		cmd, exists := commands[clean_input[0]]
		if exists {
			cmd.callback(cfg, clean_input[1:]...)
		} else {
			fmt.Println("Unknown Command")
		}
	}
}


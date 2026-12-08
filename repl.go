package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		for {
			if !scanner.Scan() {
				break
			}
			slice := cleanInput(scanner.Text())
			if len(slice) == 0 {
				continue
			}
			if err := scanner.Err(); err != nil {
				fmt.Printf("Invalid input: %s", err)
			}
			fmt.Printf("Your command was: %s\n", slice[0])
			break
		}
	}
}

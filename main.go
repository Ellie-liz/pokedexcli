package main

import (
	"fmt"
	"bufio"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for ;; {
		command := ""
		fmt.Print("Pokedex > ")
		if scanner.Scan() {
			command = scanner.Text()
		}
		commandSlice := cleanInput(command)
		commandInput := commandSlice[0]
		argumentInput := ""
		if len(commandSlice) > 1 {
			argumentInput = commandSlice[1]
		}

		commandCall(commandInput, argumentInput)
	}
}
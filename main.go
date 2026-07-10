package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		formattedInput := cleanInput(input)

		fmt.Println("Your command was: ", formattedInput[0])
	}
}

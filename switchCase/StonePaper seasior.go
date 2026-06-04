package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	var user string

	fmt.Print("Enter rock, paper or scissors: ")
	fmt.Scan(&user)

	choices := []string{"rock", "paper", "scissors"}
	computer := choices[rand.Intn(3)]

	fmt.Println("Computer:", computer)

	switch {
	case user == computer:
		fmt.Println("Draw")

	case user == "rock" && computer == "scissors":
		fmt.Println("You Win")

	case user == "paper" && computer == "rock":
		fmt.Println("You Win")

	case user == "scissors" && computer == "paper":
		fmt.Println("You Win")

	default:
		fmt.Println("Computer Wins")
	}
}

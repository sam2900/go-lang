package main

import "fmt"

// var decksize int

/*
We can declare the variables outside the function, but cannot initialise it using :=
*/

// func main() {
// 	//variable declaration
// 	// var card string = "Ace of Spades"

// 	card := "Ace of Spades"

// 	//re-assigning already declared variable
// 	// card = "Five of Diamonds"

// 	decksize = 50

// 	fmt.Println(card)
// }

// Function declaration
func main() {
	card := newCard()

	fmt.Println(card)
}

func newCard() string {
	return "Five of Diamonds"
}

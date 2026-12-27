package main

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

// // Function declaration
// func main() {
// 	card := newCard()

// 	fmt.Println(card)
// }

// func newCard() string {
// 	return "Five of Diamonds"
// }

// //slices and for loops

// func main() {
// 	//declaring a slice
// 	cards := []string{"Ace of Spades", newCard()}

// 	//appending into slice
// 	cards = append(cards, "Six of Spades")

// 	//iterating over slice
// 	for i, card := range cards {
// 		fmt.Println(i, card)
// 	}

// 	// fmt.Println(cards) -> prints the array

// }

//Custom type

func main() {
	//declaring a slice of type deck
	cards := newDeck()

	// cards.print()

	//catching multiple values from the function that returns multiple values
	hand, remainingDeck := deal(cards, 5)

	hand.print()
	remainingDeck.print()

}

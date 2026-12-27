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

func newCard() string {
	return "Five of Diamonds"
}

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
	cards := deck{"Ace of Spades", newCard()}

	//appending into slice
	cards = append(cards, "Six of Spades")

	cards.print()

	// fmt.Println(cards) -> prints the array

}

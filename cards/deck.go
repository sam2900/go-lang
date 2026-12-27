package main

import "fmt"

//create a new type of 'deck'
//which is a slice of strings

type deck []string

// custom function to create deck of cards
func newDeck() deck {
	cards := deck{}

	cardSuits := []string{"Spades", "Diamonds", "Hearts", "Clubs"}
	cardValues := []string{"Ace", "Two", "Three", "Four"}

	for _, suit := range cardSuits {
		for _, value := range cardValues {
			cards = append(cards, value+" of "+suit)
		}
	}

	return cards
}

// slice methods and multiple return values from a function
func deal(d deck, handSize int) (deck, deck) {
	return d[:handSize], d[handSize:]
}

// define custom function associated with this type
func (d deck) print() {
	for i, deck := range d {
		fmt.Println(i, deck)
	}
}

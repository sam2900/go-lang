package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
)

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

// func to convert slice of deck into a single string
func (d deck) toString() string {
	//[]string d -> type cast deck type to slice of string
	//join slice of string into a single string separated by ,
	return strings.Join([]string(d), ",")
}

// func to write deck to file
func (d deck) saveToFile(fileName string) error {
	//convert the deck into string and type caste it into slice of bytes
	return os.WriteFile(fileName, []byte(d.toString()), 0666)
}

// func to read file
func newDeckFromFile(fileName string) deck {
	//read file returns binary slice and error object
	bs, err := os.ReadFile(fileName)

	if err != nil {
		//option #1: log the error and return call to newDeck()
		//option #2: log the error and entirely quit the program
		fmt.Println("Error:", err)
		//to quit the program
		os.Exit(1)
	}

	//convert binary slice to slice of string
	s := strings.Split(string(bs), ",")

	return deck(s)
}

// func to shuffle the deck
func (d deck) shuffle() {

	for i := range d {
		newPosition := rand.IntN(len(d) - 1)

		d[i], d[newPosition] = d[newPosition], d[i]
	}
}

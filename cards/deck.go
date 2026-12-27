package main

import "fmt"

//create a new type of 'deck'
//which is a slice of strings

type deck []string

// define custom function associated with this type
func (d deck) print() {
	for i, deck := range d {
		fmt.Println(i, deck)
	}
}

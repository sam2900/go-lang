package main

import (
	"os"
	"testing"
)

func TestNewDeck(t *testing.T) {

	d := newDeck()

	if len(d) != 16 {
		//if something went wrong, notify the handler
		t.Errorf("Expected a length of 16, but got %v", len(d))
	}

	if d[0] != "Ace of Spades" {
		t.Errorf("Expected first card of Ace of Spades, but got %v", d[0])
	}

	if d[len(d)-1] != "Four of Clubs" {
		t.Errorf("Expected first card of Four of Clubs, but got %v", d[len(d)-1])
	}

}

func TestSaveToFileAndNewDeckFromFile(t *testing.T) {
	//clear test file if present
	os.Remove("_decktesting")

	//create a new deck and save it to file
	deck := newDeck()
	deck.saveToFile("_decktesting")

	//load the saved deck
	loadedDeck := newDeckFromFile("_decktesting")

	if len(loadedDeck) != 16 {
		t.Errorf("Expected a length of 16, but got %v", len(loadedDeck))
	}

	os.Remove("_decktesting")
}

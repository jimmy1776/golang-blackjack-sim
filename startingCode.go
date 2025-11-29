package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

type Card struct {
	value int
	suit  int // 0 - spades, 1 - hearts, 2 - diamonds, 3 - clubs
}

// the following formats a card into nice human readable string by mapping number values
// to their proper face card names and suit symbols using switch statements
func (card Card) getString() string {
	var suit string
	var value string

	switch card.suit {
	case 0:
		suit = "♠"
	case 1:
		suit = "♥"
	case 2:
		suit = "♦"
	case 3:
		suit = "♣"
	}

	switch card.value {
	case 11:
		value = "J"
	case 12:
		value = "K"
	case 13:
		value = "Q"
	case 1:
		value = "A"
	default:
		value = fmt.Sprintf("%d", card.value)
	}
	return value + suit

}

type Deck struct {
	cards []Card
}

// i keeps track of how many cards you have dealt so far. How many times you've gone through the loop.
func (d *Deck) dealCards(num uint) []Card {
	dealtCards := []Card{}

	for i := uint(0); i < num; i++ {
		card := d.cards[0]
		dealtCards = append(dealtCards, card)
		d.cards = d.cards[1:]
	}
	return dealtCards
}

func (d *Deck) create() {
	for i := 1; i < 13; i++ {
		for j := 0; j < 4; j++ {
			card := Card{value: i, suit: j}
			d.cards = append(d.cards, card)
		}
	}
}



func (d *Deck) shuffle() {
	rand.Shuffle(len(d.cards), func(i, j int) { d.cards[i], d.cards[j] = d.cards[j], d.cards[i] })
}

type Game struct {
	deck        Deck
	dealerCards []Card
	playerCards []Card
}

func (game *Game) dealStartingCards() {
	game.deck.create()
	game.deck.shuffle()
	game.dealerCards = game.deck.dealCards(2)
	game.playerCards = game.deck.dealCards(2)

	fmt.Printf("Player has been dealt: ")
	displayCards(game.playerCards)
	fmt.Printf("\nDealer shows: %s\n", game.dealerCards[0].getString())
}

func (game *Game) play(bet float64) float64 {
	defer fmt.Printf("\n--------------------------\n\n")

	fmt.Printf("\n--------------------------\n\n")

	game.dealStartingCards()

	// check for blackjack
	playerHasBlackjack := isBlackjack(game.playerCards)
	dealerHasBlackjack := isBlackjack(game.dealerCards)

	if playerHasBlackjack || dealerHasBlackjack {
		fmt.Printf("Player's hand: ")
		displayCards(game.playerCards)
		fmt.Printf("Dealer's hand: ")
		displayCards(game.dealerCards)

		if playerHasBlackjack && dealerHasBlackjack {
			fmt.Println("Both have blackjack. Push.")
			return 0
		} else if playerHasBlackjack {
			fmt.Println("Blackjack! You win 1.5x your bet.")
			return bet * 1.5
		} else {
			fmt.Println("Dealer has blackjack. You lose.")
			return -bet
		}
	}

	// playerTurn() returns true if the player busted
	playerBusted := game.playerTurn()
	if playerBusted {
		return -bet
	}

	// dealer's turn
	game.dealerTurn()

	// Determine the winner 0 = push, 1 = win, -1 = lost
	result := isPlayerWinner(game.playerCards, game.dealerCards)

	switch result {
	case 1:
		fmt.Println("You win!")
		return bet
	case 0:
		fmt.Println("Push.")
		return 0
	case -1:
		fmt.Println("You lose.")
		return -bet
	}

	return 0
}

/*
The following function returns true if player busted (went over 21)
false if player either stayed or hit 21
Basically, it returns true if the player lost
*/

func (game *Game) playerTurn() bool {
	for true {
		fmt.Printf("Would you like to hit or stay (H/S)")
		hitOrStay := enterString()
		if hitOrStay == "H" || hitOrStay == "h" {
			card := game.deck.dealCards(1)[0]
			game.playerCards = append(game.playerCards, card)
			fmt.Printf("You were dealt: %v\n", card.getString())
		} else {
			return false
		}
		fmt.Printf("You now have: ")
		displayCards(game.playerCards)

		value := getCardValues(game.playerCards)
		if value > 21 {
			fmt.Printf("Oops, you busted :/")
			return true
		} else if value == 21 {
			fmt.Println("21! Nice")
			return false
		}
	}
	return false
}

func (game *Game) dealerTurn() {
	fmt.Printf("Dealer shows: ")
	displayCards(game.dealerCards)

	for true {
		time.Sleep(1 * time.Second)
		if shouldDealerHit(game.dealerCards) {
			card := game.deck.dealCards(1)[0]
			game.dealerCards = append(game.dealerCards, card)
			fmt.Printf("Dealer hit and received %v\n", card.getString())
		} else {
			break
		}
		fmt.Printf("Dealer now has: ")
		displayCards(game.dealerCards)
		fmt.Println()
	}

}

func enterString() string {
    reader := bufio.NewReader(os.Stdin)
    input, err := reader.ReadString('\n')
    if err != nil {
        fmt.Println("There was an error reading your input", err)
        return ""
    }
    input = strings.TrimSpace(input) 
    return input
}


func getCardValues(cards []Card) int {
	aces := 0
	value := 0

	for _, card := range cards {
		if card.value == 1 {
			aces++
		} else {
			value += int(math.Min(10, float64(card.value)))
		}
	}
	if aces == 0 {
		return value
	}

	// this is the part where you determine if an ace is worth 1 or 11
	if value < (11 + aces - 1) {
		return value + 11 + aces - 1
	} else {
		return value + aces
	}

}

// 0 = push, 1 = win, -1 = lost
func isPlayerWinner(playerCards []Card, dealerCards []Card) int {
	playerValue := getCardValues(playerCards)
	dealerValue := getCardValues(dealerCards)

	if playerValue == dealerValue {
		return 0
	} else if playerValue > dealerValue || dealerValue > 21 {
		return 1
	} else {
		return -1
	}
}

func shouldDealerHit(dealerCards []Card) bool {
	value := getCardValues(dealerCards)
	return value <= 16
}

func isBlackjack(cards []Card) bool {
	value := getCardValues(cards)
	return value == 21 && len(cards) == 2
}

func displayCards(cards []Card) {
	value := getCardValues(cards)
	displayStr := ""
	for i, card := range cards {
		displayStr += card.getString()
		if i < len(cards)-1 {
			displayStr += " "
		}
	}
	fmt.Printf("%v=%v\n", displayStr, value)
}
func main() {
    balance := float64(100)

    for balance > 0 {
        fmt.Printf("Your balance is: $%.2f\n", balance)
        fmt.Printf("Enter your bet (q to quit): ")

        input := enterString()
        if input == "q" || input == "Q" {
            break
        }

        bet, err := strconv.ParseFloat(input, 64)
        if err != nil {
            fmt.Println("Invalid input.")
            continue
        }

        if bet > balance || bet <= 0 {
            fmt.Println("Invalid bet.")
            continue
        }

        game := Game{}
        balance += game.play(bet)
    }

    fmt.Printf("You left with: $%.2f\n", balance)
}

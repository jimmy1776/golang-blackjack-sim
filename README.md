# 🃏 Go Blackjack Simulator

A simple command-line Blackjack game written in Go.
This project deals cards, handles player actions (hit/stay), evaluates blackjack hands, and manages betting and balance — all from the terminal.

## 🎯 Features

Full 52-card deck (no jokers)

Shuffling using Go’s rand.Shuffle

Player starting hand + dealer up-card

Blackjack detection (player & dealer)

Player hit/stay loop

Dealer auto-hit rules (hits ≤16, stays ≥17)

Accurate Ace handling (1 or 11)

Betting system with running balance

Clean, readable game flow

## 📦 Installation
Clone the repo:
git clone https://github.com/<your-username>/<repo-name>.git
cd <repo-name>

Run the game:
go run startingCode.go


(Replace startingCode.go if you rename your main file.)

## 🕹️ How to Play

Start the program:

go run startingCode.go


You begin with a balance of $100.

Enter a bet amount each round.

Player is dealt 2 cards, dealer shows one card.

Choose:

H → Hit

S → Stay

Dealer plays automatically.

Win/loss is added to your balance.

Game ends when you quit or hit $0.

## 💡 Example Output
Your balance is: $100.00
Enter your bet (q to quit): 25

Player has been dealt: 6♣ 2♥ = 8
Dealer shows: 9♠
Would you like to hit or stay (H/S): h

You were dealt: 5♣
You now have: 6♣ 2♥ 5♣ = 13
...
Oops, you busted :/

--------------------------

Your balance is: $75.00

## 🛠️ Tech Stack

Go (Golang)

Standard library only (no external packages)

Terminal I/O with bufio.Reader

## 📚 File Structure
.
├── startingCode.go      # Main game logic
└── README.md            # Project documentation

## 🚧 Future Improvements

If you want to expand it, here are some good next steps:

Split into multiple files (deck.go, game.go, etc.)

Add doubling down / splitting

Add multiple players

Add card counting simulation mode

Add probability analysis (win rates)

Add tests (using Go’s testing package)

Export as a module (go mod init)

## 📄 License

MIT License. Free to use, modify, or learn from.

## 🤝 Contributing

Feel free to submit issues or pull requests!

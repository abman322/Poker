package domain

import (
	"fmt"
	"strings"
)

// Suit represents a card suit
type Suit byte

const (
	Hearts   Suit = 'H'
	Spades   Suit = 'S'
	Clubs    Suit = 'C'
	Diamonds Suit = 'D'
)

// Rank represents a card rank
type Rank byte

const (
	Two   Rank = '2'
	Three Rank = '3'
	Four  Rank = '4'
	Five  Rank = '5'
	Six   Rank = '6'
	Seven Rank = '7'
	Eight Rank = '8'
	Nine  Rank = '9'
	Ten   Rank = 'T'
	Jack  Rank = 'J'
	Queen Rank = 'Q'
	King  Rank = 'K'
	Ace   Rank = 'A'
)

// RankValue returns the numeric value of a rank (2-14, Ace=14)
func (r Rank) Value() int {
	switch r {
	case Two:
		return 2
	case Three:
		return 3
	case Four:
		return 4
	case Five:
		return 5
	case Six:
		return 6
	case Seven:
		return 7
	case Eight:
		return 8
	case Nine:
		return 9
	case Ten:
		return 10
	case Jack:
		return 11
	case Queen:
		return 12
	case King:
		return 13
	case Ace:
		return 14
	default:
		return 0
	}
}

// String returns the string representation of a rank
func (r Rank) String() string {
	return string(r)
}

// String returns the string representation of a suit
func (s Suit) String() string {
	return string(s)
}

// SuitName returns the full name of a suit
func (s Suit) Name() string {
	switch s {
	case Hearts:
		return "Hearts"
	case Spades:
		return "Spades"
	case Clubs:
		return "Clubs"
	case Diamonds:
		return "Diamonds"
	default:
		return "Unknown"
	}
}

// RankName returns the full name of a rank
func (r Rank) Name() string {
	switch r {
	case Two:
		return "Two"
	case Three:
		return "Three"
	case Four:
		return "Four"
	case Five:
		return "Five"
	case Six:
		return "Six"
	case Seven:
		return "Seven"
	case Eight:
		return "Eight"
	case Nine:
		return "Nine"
	case Ten:
		return "Ten"
	case Jack:
		return "Jack"
	case Queen:
		return "Queen"
	case King:
		return "King"
	case Ace:
		return "Ace"
	default:
		return "Unknown"
	}
}

// Card represents a playing card
type Card struct {
	Suit Suit
	Rank Rank
}

// NewCard creates a card from a 2-character string (e.g., "HA" for Ace of Hearts)
func NewCard(s string) (Card, error) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if len(s) != 2 {
		return Card{}, fmt.Errorf("invalid card format: %s (must be 2 characters)", s)
	}

	suit := Suit(s[0])
	rank := Rank(s[1])

	// Validate suit
	if suit != Hearts && suit != Spades && suit != Clubs && suit != Diamonds {
		return Card{}, fmt.Errorf("invalid suit: %c (must be H, S, C, or D)", s[0])
	}

	// Validate rank
	validRanks := []Rank{Two, Three, Four, Five, Six, Seven, Eight, Nine, Ten, Jack, Queen, King, Ace}
	isValidRank := false
	for _, r := range validRanks {
		if rank == r {
			isValidRank = true
			break
		}
	}
	if !isValidRank {
		return Card{}, fmt.Errorf("invalid rank: %c (must be 2-9, T, J, Q, K, or A)", s[1])
	}

	return Card{Suit: suit, Rank: rank}, nil
}

// String returns the 2-character representation of the card
func (c Card) String() string {
	return fmt.Sprintf("%c%c", c.Suit, c.Rank)
}

// Equals checks if two cards are equal
func (c Card) Equals(other Card) bool {
	return c.Suit == other.Suit && c.Rank == other.Rank
}

// ParseCards parses a slice of card strings into Cards
func ParseCards(cardStrings []string) ([]Card, error) {
	cards := make([]Card, len(cardStrings))
	for i, s := range cardStrings {
		card, err := NewCard(s)
		if err != nil {
			return nil, fmt.Errorf("card %d: %w", i+1, err)
		}
		cards[i] = card
	}
	return cards, nil
}

// ContainsDuplicates checks if the card slice contains any duplicate cards
func ContainsDuplicates(cards []Card) bool {
	seen := make(map[string]bool)
	for _, c := range cards {
		key := c.String()
		if seen[key] {
			return true
		}
		seen[key] = true
	}
	return false
}

// AllRanks returns all valid ranks
func AllRanks() []Rank {
	return []Rank{Two, Three, Four, Five, Six, Seven, Eight, Nine, Ten, Jack, Queen, King, Ace}
}

// AllSuits returns all valid suits
func AllSuits() []Suit {
	return []Suit{Hearts, Spades, Clubs, Diamonds}
}

// CreateDeck creates a standard 52-card deck
func CreateDeck() []Card {
	deck := make([]Card, 0, 52)
	for _, suit := range AllSuits() {
		for _, rank := range AllRanks() {
			deck = append(deck, Card{Suit: suit, Rank: rank})
		}
	}
	return deck
}

// RemoveCards returns a new slice with the specified cards removed
func RemoveCards(deck []Card, toRemove []Card) []Card {
	removeSet := make(map[string]bool)
	for _, c := range toRemove {
		removeSet[c.String()] = true
	}

	result := make([]Card, 0, len(deck)-len(toRemove))
	for _, c := range deck {
		if !removeSet[c.String()] {
			result = append(result, c)
		}
	}
	return result
}

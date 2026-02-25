package domain

import (
	"fmt"
	"sort"
	"strings"
)

// HandCategory represents the type of poker hand
type HandCategory int

const (
	HighCard HandCategory = iota + 1
	OnePair
	TwoPairs
	ThreeOfAKind
	Straight
	Flush
	FullHouse
	FourOfAKind
	StraightFlush
	RoyalFlush
)

// String returns the name of the hand category
func (h HandCategory) String() string {
	switch h {
	case HighCard:
		return "High Card"
	case OnePair:
		return "One Pair"
	case TwoPairs:
		return "Two Pairs"
	case ThreeOfAKind:
		return "Three of a Kind"
	case Straight:
		return "Straight"
	case Flush:
		return "Flush"
	case FullHouse:
		return "Full House"
	case FourOfAKind:
		return "Four of a Kind"
	case StraightFlush:
		return "Straight Flush"
	case RoyalFlush:
		return "Royal Flush"
	default:
		return "Unknown"
	}
}

// HandResult represents the result of evaluating a poker hand
type HandResult struct {
	Category    HandCategory `json:"category"`
	CategoryStr string       `json:"category_name"`
	BestCards   []Card       `json:"best_cards"`
	Score       int64        `json:"score"`
	Kickers     []int        `json:"kickers"`
	Description string       `json:"description"`
}

// NewHandResult creates a new HandResult
func NewHandResult(category HandCategory, bestCards []Card, score int64, kickers []int, description string) HandResult {
	return HandResult{
		Category:    category,
		CategoryStr: category.String(),
		BestCards:   bestCards,
		Score:       score,
		Kickers:     kickers,
		Description: description,
	}
}

// Compare compares two hand results
// Returns: 1 if h > other, -1 if h < other, 0 if equal
func (h HandResult) Compare(other HandResult) int {
	if h.Score > other.Score {
		return 1
	}
	if h.Score < other.Score {
		return -1
	}
	return 0
}

// FormatCards returns a human-readable string of the best cards
func (h HandResult) FormatCards() string {
	cardStrs := make([]string, len(h.BestCards))
	for i, c := range h.BestCards {
		cardStrs[i] = c.String()
	}
	return strings.Join(cardStrs, ", ")
}

// SortCardsByRank sorts cards by rank in descending order
func SortCardsByRank(cards []Card) []Card {
	sorted := make([]Card, len(cards))
	copy(sorted, cards)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Rank.Value() > sorted[j].Rank.Value()
	})
	return sorted
}

// GroupByRank groups cards by their rank
func GroupByRank(cards []Card) map[Rank][]Card {
	groups := make(map[Rank][]Card)
	for _, c := range cards {
		groups[c.Rank] = append(groups[c.Rank], c)
	}
	return groups
}

// GroupBySuit groups cards by their suit
func GroupBySuit(cards []Card) map[Suit][]Card {
	groups := make(map[Suit][]Card)
	for _, c := range cards {
		groups[c.Suit] = append(groups[c.Suit], c)
	}
	return groups
}

// FormatCardsSlice formats a slice of cards as a string
func FormatCardsSlice(cards []Card) string {
	strs := make([]string, len(cards))
	for i, c := range cards {
		strs[i] = c.String()
	}
	return strings.Join(strs, ", ")
}

// DescribeHand generates a human-readable description of a hand
func DescribeHand(category HandCategory, cards []Card) string {
	sorted := SortCardsByRank(cards)
	switch category {
	case RoyalFlush:
		return fmt.Sprintf("Royal Flush of %s", cards[0].Suit.Name())
	case StraightFlush:
		return fmt.Sprintf("Straight Flush, %s high", sorted[0].Rank.Name())
	case FourOfAKind:
		groups := GroupByRank(cards)
		for rank, group := range groups {
			if len(group) == 4 {
				return fmt.Sprintf("Four of a Kind, %ss", rank.Name())
			}
		}
	case FullHouse:
		groups := GroupByRank(cards)
		var threeRank, twoRank Rank
		for rank, group := range groups {
			if len(group) == 3 {
				threeRank = rank
			} else if len(group) == 2 {
				twoRank = rank
			}
		}
		return fmt.Sprintf("Full House, %ss full of %ss", threeRank.Name(), twoRank.Name())
	case Flush:
		return fmt.Sprintf("Flush, %s high", sorted[0].Rank.Name())
	case Straight:
		return fmt.Sprintf("Straight, %s high", sorted[0].Rank.Name())
	case ThreeOfAKind:
		groups := GroupByRank(cards)
		for rank, group := range groups {
			if len(group) == 3 {
				return fmt.Sprintf("Three of a Kind, %ss", rank.Name())
			}
		}
	case TwoPairs:
		groups := GroupByRank(cards)
		pairs := []Rank{}
		for rank, group := range groups {
			if len(group) == 2 {
				pairs = append(pairs, rank)
			}
		}
		sort.Slice(pairs, func(i, j int) bool {
			return pairs[i].Value() > pairs[j].Value()
		})
		return fmt.Sprintf("Two Pairs, %ss and %ss", pairs[0].Name(), pairs[1].Name())
	case OnePair:
		groups := GroupByRank(cards)
		for rank, group := range groups {
			if len(group) == 2 {
				return fmt.Sprintf("Pair of %ss", rank.Name())
			}
		}
	case HighCard:
		return fmt.Sprintf("High Card, %s", sorted[0].Rank.Name())
	}
	return category.String()
}

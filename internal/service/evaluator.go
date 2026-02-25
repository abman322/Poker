package service

import (
	"fmt"
	"sort"

	"poker/internal/domain"
)

// Evaluator provides hand evaluation functionality
type Evaluator struct{}

// NewEvaluator creates a new Evaluator instance
func NewEvaluator() *Evaluator {
	return &Evaluator{}
}

// Evaluate evaluates the best 5-card hand from player and community cards
func (e *Evaluator) Evaluate(playerCards, communityCards []domain.Card) (domain.HandResult, error) {
	if len(playerCards) != 2 {
		return domain.HandResult{}, fmt.Errorf("player must have exactly 2 cards, got %d", len(playerCards))
	}
	if len(communityCards) != 5 {
		return domain.HandResult{}, fmt.Errorf("community must have exactly 5 cards, got %d", len(communityCards))
	}

	// Combine all 7 cards
	allCards := make([]domain.Card, 0, 7)
	allCards = append(allCards, playerCards...)
	allCards = append(allCards, communityCards...)

	// Check for duplicates
	if domain.ContainsDuplicates(allCards) {
		return domain.HandResult{}, fmt.Errorf("duplicate cards detected")
	}

	// Find the best 5-card combination
	return e.findBestHand(allCards), nil
}

// EvaluateFiveCards evaluates exactly 5 cards
func (e *Evaluator) EvaluateFiveCards(cards []domain.Card) domain.HandResult {
	if len(cards) != 5 {
		return domain.HandResult{}
	}
	return e.evaluateHand(cards)
}

// findBestHand finds the best 5-card hand from 7 cards
func (e *Evaluator) findBestHand(cards []domain.Card) domain.HandResult {
	// Generate all C(7,5) = 21 combinations
	combinations := e.generateCombinations(cards, 5)

	var bestResult domain.HandResult
	bestResult.Score = -1

	for _, combo := range combinations {
		result := e.evaluateHand(combo)
		if result.Score > bestResult.Score {
			bestResult = result
		}
	}

	return bestResult
}

// generateCombinations generates all k-combinations of the cards
func (e *Evaluator) generateCombinations(cards []domain.Card, k int) [][]domain.Card {
	n := len(cards)
	if k > n {
		return nil
	}

	var result [][]domain.Card
	indices := make([]int, k)

	// Initialize indices
	for i := range indices {
		indices[i] = i
	}

	for {
		// Create combination from current indices
		combo := make([]domain.Card, k)
		for i, idx := range indices {
			combo[i] = cards[idx]
		}
		result = append(result, combo)

		// Find the rightmost index that can be incremented
		i := k - 1
		for i >= 0 && indices[i] == n-k+i {
			i--
		}

		// If no index can be incremented, we're done
		if i < 0 {
			break
		}

		// Increment this index and reset all indices to its right
		indices[i]++
		for j := i + 1; j < k; j++ {
			indices[j] = indices[j-1] + 1
		}
	}

	return result
}

// evaluateHand evaluates exactly 5 cards and returns the hand result
func (e *Evaluator) evaluateHand(cards []domain.Card) domain.HandResult {
	// Sort cards by rank descending
	sorted := domain.SortCardsByRank(cards)

	// Get rank counts and suit counts
	rankCounts := make(map[int]int)
	suitCounts := make(map[domain.Suit]int)
	ranks := make([]int, 5)

	for i, c := range sorted {
		ranks[i] = c.Rank.Value()
		rankCounts[c.Rank.Value()]++
		suitCounts[c.Suit]++
	}

	// Check for flush (all same suit)
	isFlush := false
	for _, count := range suitCounts {
		if count == 5 {
			isFlush = true
			break
		}
	}

	// Check for straight
	isStraight, highCard := e.checkStraight(ranks)

	// Evaluate hand category
	category, kickers := e.categorizeHand(rankCounts, ranks, isFlush, isStraight, highCard)

	// Calculate score
	score := e.calculateScore(category, kickers)

	// Generate description
	description := domain.DescribeHand(category, sorted)

	return domain.NewHandResult(category, sorted, score, kickers, description)
}

// checkStraight checks if the hand is a straight and returns the high card
func (e *Evaluator) checkStraight(ranks []int) (bool, int) {
	// ranks are sorted descending
	sorted := make([]int, len(ranks))
	copy(sorted, ranks)
	sort.Sort(sort.Reverse(sort.IntSlice(sorted)))

	// Check normal straight (e.g., 10-J-Q-K-A)
	isNormalStraight := true
	for i := 1; i < 5; i++ {
		if sorted[i-1]-sorted[i] != 1 {
			isNormalStraight = false
			break
		}
	}
	if isNormalStraight {
		return true, sorted[0]
	}

	// Check ace-low straight (A-2-3-4-5)
	// Ace = 14, so we need [14, 5, 4, 3, 2]
	if sorted[0] == 14 && sorted[1] == 5 && sorted[2] == 4 && sorted[3] == 3 && sorted[4] == 2 {
		return true, 5 // 5-high straight (wheel)
	}

	return false, 0
}

// categorizeHand determines the hand category and kickers
func (e *Evaluator) categorizeHand(rankCounts map[int]int, ranks []int, isFlush, isStraight bool, straightHigh int) (domain.HandCategory, []int) {
	// Count pairs, trips, quads
	var pairs, trips, quads []int
	var singles []int

	for rank, count := range rankCounts {
		switch count {
		case 4:
			quads = append(quads, rank)
		case 3:
			trips = append(trips, rank)
		case 2:
			pairs = append(pairs, rank)
		case 1:
			singles = append(singles, rank)
		}
	}

	// Sort all groups descending
	sort.Sort(sort.Reverse(sort.IntSlice(quads)))
	sort.Sort(sort.Reverse(sort.IntSlice(trips)))
	sort.Sort(sort.Reverse(sort.IntSlice(pairs)))
	sort.Sort(sort.Reverse(sort.IntSlice(singles)))

	// Royal Flush: A-K-Q-J-T all same suit
	if isFlush && isStraight && straightHigh == 14 {
		return domain.RoyalFlush, []int{14}
	}

	// Straight Flush
	if isFlush && isStraight {
		return domain.StraightFlush, []int{straightHigh}
	}

	// Four of a Kind
	if len(quads) == 1 {
		kickers := append([]int{quads[0]}, singles...)
		return domain.FourOfAKind, kickers
	}

	// Full House
	if len(trips) == 1 && len(pairs) == 1 {
		return domain.FullHouse, []int{trips[0], pairs[0]}
	}

	// Flush
	if isFlush {
		return domain.Flush, ranks
	}

	// Straight
	if isStraight {
		return domain.Straight, []int{straightHigh}
	}

	// Three of a Kind
	if len(trips) == 1 {
		kickers := append([]int{trips[0]}, singles...)
		return domain.ThreeOfAKind, kickers
	}

	// Two Pairs
	if len(pairs) == 2 {
		kickers := append(pairs, singles...)
		return domain.TwoPairs, kickers
	}

	// One Pair
	if len(pairs) == 1 {
		kickers := append([]int{pairs[0]}, singles...)
		return domain.OnePair, kickers
	}

	// High Card
	return domain.HighCard, ranks
}

// calculateScore calculates a deterministic score for hand comparison
// Score is encoded as: Category (4 bits) + Kickers (5 * 4 bits) = 24 bits total
// This ensures proper ordering: any hand of a higher category beats any hand of a lower category
func (e *Evaluator) calculateScore(category domain.HandCategory, kickers []int) int64 {
	// Category occupies the highest bits
	score := int64(category) << 20

	// Add up to 5 kickers (4 bits each, max rank is 14 which fits in 4 bits)
	for i := 0; i < len(kickers) && i < 5; i++ {
		shift := (4 - i) * 4
		score |= int64(kickers[i]) << shift
	}

	return score
}

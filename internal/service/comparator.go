package service

import (
	"fmt"

	"poker/internal/domain"
)

// Comparator provides hand comparison functionality
type Comparator struct {
	evaluator *Evaluator
}

// NewComparator creates a new Comparator instance
func NewComparator(evaluator *Evaluator) *Comparator {
	return &Comparator{
		evaluator: evaluator,
	}
}

// Compare compares two players' hands against community cards
func (c *Comparator) Compare(player1Cards, player2Cards, communityCards []domain.Card) (domain.CompareResponse, error) {
	// Validate input
	if len(player1Cards) != 2 {
		return domain.CompareResponse{}, fmt.Errorf("player1 must have exactly 2 cards, got %d", len(player1Cards))
	}
	if len(player2Cards) != 2 {
		return domain.CompareResponse{}, fmt.Errorf("player2 must have exactly 2 cards, got %d", len(player2Cards))
	}
	if len(communityCards) != 5 {
		return domain.CompareResponse{}, fmt.Errorf("community must have exactly 5 cards, got %d", len(communityCards))
	}

	// Check for duplicates across all cards
	allCards := make([]domain.Card, 0, 9)
	allCards = append(allCards, player1Cards...)
	allCards = append(allCards, player2Cards...)
	allCards = append(allCards, communityCards...)
	if domain.ContainsDuplicates(allCards) {
		return domain.CompareResponse{}, fmt.Errorf("duplicate cards detected")
	}

	// Evaluate both hands
	hand1, err := c.evaluator.Evaluate(player1Cards, communityCards)
	if err != nil {
		return domain.CompareResponse{}, fmt.Errorf("evaluating player1: %w", err)
	}

	hand2, err := c.evaluator.Evaluate(player2Cards, communityCards)
	if err != nil {
		return domain.CompareResponse{}, fmt.Errorf("evaluating player2: %w", err)
	}

	// Compare hands
	comparison := hand1.Compare(hand2)

	var winner string
	var explanation string

	switch comparison {
	case 1:
		winner = "player1"
		explanation = c.generateExplanation(hand1, hand2, "Player 1")
	case -1:
		winner = "player2"
		explanation = c.generateExplanation(hand2, hand1, "Player 2")
	case 0:
		winner = "tie"
		explanation = fmt.Sprintf("Both players have %s with identical kickers", hand1.CategoryStr)
	}

	return domain.CompareResponse{
		Player1:     domain.ToPlayerHandResult(hand1),
		Player2:     domain.ToPlayerHandResult(hand2),
		Winner:      winner,
		Explanation: explanation,
	}, nil
}

// CompareMultiple compares a player's hand against multiple opponents
// Returns: 1 if player wins, 0 if tie, -1 if player loses
func (c *Comparator) CompareMultiple(playerHand domain.HandResult, opponentHands []domain.HandResult) int {
	playerWins := true
	isTie := false

	for _, opponent := range opponentHands {
		cmp := playerHand.Compare(opponent)
		if cmp < 0 {
			// Player loses to at least one opponent
			return -1
		}
		if cmp == 0 {
			isTie = true
		}
	}

	if playerWins && !isTie {
		return 1
	}
	if isTie {
		return 0
	}
	return -1
}

// generateExplanation generates a human-readable explanation of the comparison
func (c *Comparator) generateExplanation(winner, loser domain.HandResult, winnerName string) string {
	if winner.Category != loser.Category {
		return fmt.Sprintf("%s wins with %s over %s",
			winnerName, winner.Description, loser.Description)
	}

	// Same category, won by kicker
	return fmt.Sprintf("%s wins with %s (higher kicker)",
		winnerName, winner.Description)
}

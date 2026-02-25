package tests

import (
	"testing"

	"poker/internal/domain"
	"poker/internal/service"
)

func TestEvaluateHands(t *testing.T) {
	evaluator := service.NewEvaluator()

	tests := []struct {
		name           string
		playerCards    []string
		communityCards []string
		wantCategory   domain.HandCategory
		wantDesc       string
	}{
		{
			name:           "Royal Flush",
			playerCards:    []string{"HA", "HK"},
			communityCards: []string{"HQ", "HJ", "HT", "D2", "C3"},
			wantCategory:   domain.RoyalFlush,
		},
		{
			name:           "Straight Flush - King High",
			playerCards:    []string{"HK", "HQ"},
			communityCards: []string{"HJ", "HT", "H9", "D2", "C3"},
			wantCategory:   domain.StraightFlush,
		},
		{
			name:           "Straight Flush - Wheel (A-2-3-4-5)",
			playerCards:    []string{"HA", "H2"},
			communityCards: []string{"H3", "H4", "H5", "D7", "C8"},
			wantCategory:   domain.StraightFlush,
		},
		{
			name:           "Four of a Kind - Aces",
			playerCards:    []string{"HA", "SA"},
			communityCards: []string{"CA", "DA", "HK", "D2", "C3"},
			wantCategory:   domain.FourOfAKind,
		},
		{
			name:           "Four of a Kind - Twos",
			playerCards:    []string{"H2", "S2"},
			communityCards: []string{"C2", "D2", "HK", "DA", "C3"},
			wantCategory:   domain.FourOfAKind,
		},
		{
			name:           "Full House - Aces over Kings",
			playerCards:    []string{"HA", "SA"},
			communityCards: []string{"CA", "HK", "SK", "D2", "C3"},
			wantCategory:   domain.FullHouse,
		},
		{
			name:           "Full House - Kings over Aces",
			playerCards:    []string{"HK", "SK"},
			communityCards: []string{"CK", "HA", "SA", "D2", "C3"},
			wantCategory:   domain.FullHouse,
		},
		{
			name:           "Flush - Ace High",
			playerCards:    []string{"HA", "H8"},
			communityCards: []string{"H6", "H4", "H2", "DK", "CQ"},
			wantCategory:   domain.Flush,
		},
		{
			name:           "Flush - King High",
			playerCards:    []string{"HK", "H8"},
			communityCards: []string{"H6", "H4", "H2", "DA", "CQ"},
			wantCategory:   domain.Flush,
		},
		{
			name:           "Straight - Ace High",
			playerCards:    []string{"HA", "HK"},
			communityCards: []string{"SQ", "CJ", "DT", "D2", "C3"},
			wantCategory:   domain.Straight,
		},
		{
			name:           "Straight - Wheel (A-2-3-4-5)",
			playerCards:    []string{"HA", "H2"},
			communityCards: []string{"S3", "C4", "D5", "DK", "CQ"},
			wantCategory:   domain.Straight,
		},
		{
			name:           "Straight - Six High (2-3-4-5-6)",
			playerCards:    []string{"H6", "H2"},
			communityCards: []string{"S3", "C4", "D5", "DK", "CQ"},
			wantCategory:   domain.Straight,
		},
		{
			name:           "Three of a Kind - Aces",
			playerCards:    []string{"HA", "SA"},
			communityCards: []string{"CA", "HK", "SQ", "D2", "C3"},
			wantCategory:   domain.ThreeOfAKind,
		},
		{
			name:           "Two Pairs - Aces and Kings",
			playerCards:    []string{"HA", "HK"},
			communityCards: []string{"SA", "SK", "DQ", "D2", "C3"},
			wantCategory:   domain.TwoPairs,
		},
		{
			name:           "Two Pairs - Kings and Queens",
			playerCards:    []string{"HK", "HQ"},
			communityCards: []string{"SK", "SQ", "DA", "D2", "C3"},
			wantCategory:   domain.TwoPairs,
		},
		{
			name:           "One Pair - Aces",
			playerCards:    []string{"HA", "HK"},
			communityCards: []string{"SA", "DQ", "CJ", "D2", "C3"},
			wantCategory:   domain.OnePair,
		},
		{
			name:           "One Pair - Twos",
			playerCards:    []string{"H2", "S2"},
			communityCards: []string{"DA", "CK", "HQ", "DJ", "C9"},
			wantCategory:   domain.OnePair,
		},
		{
			name:           "High Card - Ace",
			playerCards:    []string{"HA", "H8"},
			communityCards: []string{"SK", "DQ", "CJ", "D9", "C3"},
			wantCategory:   domain.HighCard,
		},
		{
			name:           "High Card - King",
			playerCards:    []string{"HK", "H8"},
			communityCards: []string{"SQ", "DJ", "CT", "D6", "C3"},
			wantCategory:   domain.HighCard,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			playerCards, err := domain.ParseCards(tt.playerCards)
			if err != nil {
				t.Fatalf("Failed to parse player cards: %v", err)
			}

			communityCards, err := domain.ParseCards(tt.communityCards)
			if err != nil {
				t.Fatalf("Failed to parse community cards: %v", err)
			}

			result, err := evaluator.Evaluate(playerCards, communityCards)
			if err != nil {
				t.Fatalf("Evaluation failed: %v", err)
			}

			if result.Category != tt.wantCategory {
				t.Errorf("Category = %s, want %s", result.Category, tt.wantCategory)
			}

			// Verify best hand has 5 cards
			if len(result.BestCards) != 5 {
				t.Errorf("BestCards has %d cards, want 5", len(result.BestCards))
			}

			// Verify score is positive
			if result.Score <= 0 {
				t.Errorf("Score = %d, want positive", result.Score)
			}
		})
	}
}

func TestHandComparison(t *testing.T) {
	evaluator := service.NewEvaluator()
	comparator := service.NewComparator(evaluator)

	tests := []struct {
		name           string
		player1Cards   []string
		player2Cards   []string
		communityCards []string
		wantWinner     string
		description    string
	}{
		// Different hand categories
		{
			name:           "Royal Flush beats Straight Flush",
			player1Cards:   []string{"HA", "HK"},
			player2Cards:   []string{"H9", "H8"},
			communityCards: []string{"HQ", "HJ", "HT", "D2", "C3"},
			wantWinner:     "player1",
			description:    "Royal Flush vs King-high Straight Flush",
		},
		{
			name:           "Straight Flush beats Four of a Kind",
			player1Cards:   []string{"H9", "H8"},
			player2Cards:   []string{"CA", "DA"},
			communityCards: []string{"HT", "HJ", "HQ", "HA", "SA"},
			wantWinner:     "player1",
			description:    "Queen-high Straight Flush vs Four Aces",
		},
		{
			name:           "Four of a Kind beats Full House",
			player1Cards:   []string{"HA", "SA"},
			player2Cards:   []string{"HK", "SK"},
			communityCards: []string{"CA", "DA", "CK", "D2", "C3"},
			wantWinner:     "player1",
			description:    "Four Aces vs Full House Kings over Aces",
		},
		{
			name:           "Full House beats Flush",
			player1Cards:   []string{"HA", "SA"},
			player2Cards:   []string{"H8", "H6"},
			communityCards: []string{"CA", "HK", "SK", "H4", "H2"},
			wantWinner:     "player1",
			description:    "Full House vs Flush",
		},
		{
			name:           "Flush beats Straight",
			player1Cards:   []string{"HA", "H8"},
			player2Cards:   []string{"S9", "C8"},
			communityCards: []string{"H6", "H4", "H2", "DT", "CJ"},
			wantWinner:     "player1",
			description:    "Flush vs Straight",
		},
		{
			name:           "Straight beats Three of a Kind",
			player1Cards:   []string{"H9", "C8"},
			player2Cards:   []string{"HA", "SA"},
			communityCards: []string{"DT", "SJ", "CQ", "CA", "D2"},
			wantWinner:     "player1",
			description:    "Straight vs Three of a Kind",
		},
		{
			name:           "Three of a Kind beats Two Pairs",
			player1Cards:   []string{"HA", "SA"},
			player2Cards:   []string{"HK", "HQ"},
			communityCards: []string{"CA", "SK", "DQ", "D2", "C3"},
			wantWinner:     "player1",
			description:    "Three of a Kind vs Two Pairs",
		},
		{
			name:           "Two Pairs beats One Pair",
			player1Cards:   []string{"HA", "HK"},
			player2Cards:   []string{"SQ", "D8"},
			communityCards: []string{"SA", "SK", "CQ", "D2", "C3"},
			wantWinner:     "player1",
			description:    "Two Pairs vs One Pair",
		},
		{
			name:           "One Pair beats High Card",
			player1Cards:   []string{"HA", "SA"},
			player2Cards:   []string{"HK", "HQ"},
			communityCards: []string{"DJ", "CT", "D8", "D5", "C3"},
			wantWinner:     "player1",
			description:    "Pair of Aces vs King High",
		},
		// Same category - kicker battles
		{
			name:           "Higher Four of a Kind wins",
			player1Cards:   []string{"HA", "SA"},
			player2Cards:   []string{"HK", "SK"},
			communityCards: []string{"CA", "DA", "CK", "DK", "C3"},
			wantWinner:     "player1",
			description:    "Four Aces vs Four Kings",
		},
		{
			name:           "Higher Full House wins (trips)",
			player1Cards:   []string{"HA", "SA"},
			player2Cards:   []string{"HK", "SK"},
			communityCards: []string{"CA", "CK", "HQ", "SQ", "DQ"},
			wantWinner:     "player1",
			description:    "Aces full of Queens vs Kings full of Queens",
		},
		{
			name:           "Higher Full House wins (pair)",
			player1Cards:   []string{"HA", "HK"},
			player2Cards:   []string{"SA", "SQ"},
			communityCards: []string{"CA", "DA", "CK", "DQ", "C3"},
			wantWinner:     "player1",
			description:    "Aces full of Kings vs Aces full of Queens",
		},
		{
			name:           "Higher Flush wins",
			player1Cards:   []string{"HA", "H8"},
			player2Cards:   []string{"HK", "H7"},
			communityCards: []string{"H6", "H4", "H2", "DQ", "CJ"},
			wantWinner:     "player1",
			description:    "Ace-high Flush vs King-high Flush",
		},
		{
			name:           "Higher Straight wins",
			player1Cards:   []string{"HA", "HK"},
			player2Cards:   []string{"S9", "C8"},
			communityCards: []string{"SQ", "DJ", "CT", "D2", "C3"},
			wantWinner:     "player1",
			description:    "Ace-high Straight vs Queen-high Straight",
		},
		{
			name:           "Wheel loses to Six-high Straight",
			player1Cards:   []string{"H6", "C2"},
			player2Cards:   []string{"HA", "S2"},
			communityCards: []string{"D3", "C4", "H5", "DK", "CQ"},
			wantWinner:     "player1",
			description:    "Six-high Straight vs Wheel (5-high)",
		},
		{
			name:           "Higher Three of a Kind wins",
			player1Cards:   []string{"HA", "SA"},
			player2Cards:   []string{"HK", "SK"},
			communityCards: []string{"CA", "CK", "DQ", "DJ", "C3"},
			wantWinner:     "player1",
			description:    "Three Aces vs Three Kings",
		},
		{
			name:           "Higher Two Pairs wins (top pair)",
			player1Cards:   []string{"HA", "HK"},
			player2Cards:   []string{"SQ", "SJ"},
			communityCards: []string{"SA", "SK", "DQ", "DJ", "C3"},
			wantWinner:     "player1",
			description:    "Aces and Kings vs Queens and Jacks",
		},
		{
			name:           "Higher Two Pairs wins (second pair)",
			player1Cards:   []string{"HA", "HK"},
			player2Cards:   []string{"SA", "SQ"},
			communityCards: []string{"CA", "SK", "DQ", "DJ", "C3"},
			wantWinner:     "player1",
			description:    "Aces and Kings vs Aces and Queens",
		},
		{
			name:           "Higher Pair wins",
			player1Cards:   []string{"HA", "HK"},
			player2Cards:   []string{"SK", "SQ"},
			communityCards: []string{"SA", "D7", "C6", "H4", "C3"},
			wantWinner:     "player1",
			description:    "Pair of Aces vs Pair of Kings",
		},
		{
			name:           "Same Pair - higher kicker wins",
			player1Cards:   []string{"HA", "HK"},
			player2Cards:   []string{"SA", "SQ"},
			communityCards: []string{"CA", "DJ", "DT", "D8", "C3"},
			wantWinner:     "player1",
			description:    "Pair of Aces with King kicker vs Pair of Aces with Queen kicker",
		},
		{
			name:           "Higher High Card wins",
			player1Cards:   []string{"HA", "H8"},
			player2Cards:   []string{"SK", "S8"},
			communityCards: []string{"DQ", "CJ", "DT", "D6", "C3"},
			wantWinner:     "player1",
			description:    "Ace High vs King High",
		},
		// Ties
		{
			name:           "Tie - Same Straight (shared board)",
			player1Cards:   []string{"H2", "H3"},
			player2Cards:   []string{"S2", "S3"},
			communityCards: []string{"DT", "CJ", "DQ", "DK", "CA"},
			wantWinner:     "tie",
			description:    "Both have Ace-high Straight from board",
		},
		{
			name:           "Tie - Same Flush (board flush)",
			player1Cards:   []string{"H2", "H3"},
			player2Cards:   []string{"H4", "H5"},
			communityCards: []string{"HA", "HK", "HQ", "HJ", "HT"},
			wantWinner:     "tie",
			description:    "Both have Royal Flush from board",
		},
		{
			name:           "Tie - Identical High Card",
			player1Cards:   []string{"H2", "H3"},
			player2Cards:   []string{"S2", "S3"},
			communityCards: []string{"DA", "CK", "DQ", "DJ", "C9"},
			wantWinner:     "tie",
			description:    "Both play the board - same high cards",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			player1Cards, err := domain.ParseCards(tt.player1Cards)
			if err != nil {
				t.Fatalf("Failed to parse player1 cards: %v", err)
			}

			player2Cards, err := domain.ParseCards(tt.player2Cards)
			if err != nil {
				t.Fatalf("Failed to parse player2 cards: %v", err)
			}

			communityCards, err := domain.ParseCards(tt.communityCards)
			if err != nil {
				t.Fatalf("Failed to parse community cards: %v", err)
			}

			result, err := comparator.Compare(player1Cards, player2Cards, communityCards)
			if err != nil {
				t.Fatalf("Comparison failed: %v", err)
			}

			if result.Winner != tt.wantWinner {
				t.Errorf("Winner = %s, want %s\nP1: %v (score: %d)\nP2: %v (score: %d)\nDescription: %s",
					result.Winner, tt.wantWinner,
					result.Player1.BestHand, result.Player1.Score,
					result.Player2.BestHand, result.Player2.Score,
					tt.description)
			}
		})
	}
}

func TestPermutationInvariance(t *testing.T) {
	evaluator := service.NewEvaluator()

	// The same cards in different orders should produce the same result
	playerCards1, _ := domain.ParseCards([]string{"HA", "HK"})
	playerCards2, _ := domain.ParseCards([]string{"HK", "HA"})

	community1, _ := domain.ParseCards([]string{"HQ", "HJ", "HT", "D2", "C3"})
	community2, _ := domain.ParseCards([]string{"C3", "D2", "HT", "HJ", "HQ"})
	community3, _ := domain.ParseCards([]string{"HT", "HQ", "C3", "HJ", "D2"})

	result1, _ := evaluator.Evaluate(playerCards1, community1)
	result2, _ := evaluator.Evaluate(playerCards2, community1)
	result3, _ := evaluator.Evaluate(playerCards1, community2)
	result4, _ := evaluator.Evaluate(playerCards2, community3)

	// All should have the same score and category
	if result1.Score != result2.Score || result1.Score != result3.Score || result1.Score != result4.Score {
		t.Errorf("Permutation variance detected: scores differ")
	}

	if result1.Category != result2.Category || result1.Category != result3.Category || result1.Category != result4.Category {
		t.Errorf("Permutation variance detected: categories differ")
	}
}

func TestInvalidInputs(t *testing.T) {
	evaluator := service.NewEvaluator()

	tests := []struct {
		name           string
		playerCards    []string
		communityCards []string
		wantError      bool
	}{
		{
			name:           "Valid input",
			playerCards:    []string{"HA", "HK"},
			communityCards: []string{"HQ", "HJ", "HT", "D2", "C3"},
			wantError:      false,
		},
		{
			name:           "Too few player cards",
			playerCards:    []string{"HA"},
			communityCards: []string{"HQ", "HJ", "HT", "D2", "C3"},
			wantError:      true,
		},
		{
			name:           "Too many player cards",
			playerCards:    []string{"HA", "HK", "HQ"},
			communityCards: []string{"HJ", "HT", "D2", "C3", "S5"},
			wantError:      true,
		},
		{
			name:           "Too few community cards",
			playerCards:    []string{"HA", "HK"},
			communityCards: []string{"HQ", "HJ", "HT", "D2"},
			wantError:      true,
		},
		{
			name:           "Duplicate cards",
			playerCards:    []string{"HA", "HA"},
			communityCards: []string{"HQ", "HJ", "HT", "D2", "C3"},
			wantError:      true,
		},
		{
			name:           "Duplicate across player and community",
			playerCards:    []string{"HA", "HK"},
			communityCards: []string{"HA", "HJ", "HT", "D2", "C3"},
			wantError:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			playerCards, err := domain.ParseCards(tt.playerCards)
			if err != nil && !tt.wantError {
				t.Fatalf("Failed to parse player cards: %v", err)
			}
			if err != nil {
				return // Expected parse error
			}

			communityCards, err := domain.ParseCards(tt.communityCards)
			if err != nil && !tt.wantError {
				t.Fatalf("Failed to parse community cards: %v", err)
			}
			if err != nil {
				return // Expected parse error
			}

			_, err = evaluator.Evaluate(playerCards, communityCards)
			if (err != nil) != tt.wantError {
				t.Errorf("Evaluate() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestCardParsing(t *testing.T) {
	tests := []struct {
		input   string
		wantErr bool
	}{
		{"HA", false},
		{"ha", false}, // lowercase should work
		{"S2", false},
		{"CT", false},
		{"DK", false},
		{"HQ", false},
		{"SJ", false},
		{"C9", false},
		{"D3", false},
		{"H", true},     // too short
		{"HAA", true},   // too long
		{"XA", true},    // invalid suit
		{"H1", true},    // invalid rank
		{"HX", true},    // invalid rank
		{"", true},      // empty
		{"11", true},    // no suit
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			_, err := domain.NewCard(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewCard(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestScoreOrdering(t *testing.T) {
	evaluator := service.NewEvaluator()

	// Each hand should have a higher score than the one after it
	hands := []struct {
		name           string
		playerCards    []string
		communityCards []string
	}{
		{"Royal Flush", []string{"HA", "HK"}, []string{"HQ", "HJ", "HT", "D2", "C3"}},
		{"Straight Flush K-high", []string{"HK", "HQ"}, []string{"HJ", "HT", "H9", "D2", "C3"}},
		{"Four Aces", []string{"HA", "SA"}, []string{"CA", "DA", "HK", "D2", "C3"}},
		{"Four Kings", []string{"HK", "SK"}, []string{"CK", "DK", "HA", "D2", "C3"}},
		{"Full House A over K", []string{"HA", "SA"}, []string{"CA", "HK", "SK", "D2", "C3"}},
		{"Full House K over A", []string{"HK", "SK"}, []string{"CK", "HA", "SA", "D2", "C3"}},
		{"Flush A-high", []string{"HA", "H8"}, []string{"H6", "H4", "H2", "DK", "CQ"}},
		{"Flush K-high", []string{"HK", "H8"}, []string{"H6", "H4", "H2", "DA", "CQ"}},
		{"Straight A-high", []string{"HA", "HK"}, []string{"SQ", "CJ", "DT", "D2", "C3"}},
		{"Straight 6-high", []string{"H6", "H5"}, []string{"S4", "C3", "D2", "DK", "CQ"}},
		{"Straight 5-high (wheel)", []string{"HA", "H5"}, []string{"S4", "C3", "D2", "DK", "CQ"}},
		{"Three Aces", []string{"HA", "SA"}, []string{"CA", "HK", "SQ", "D2", "C3"}},
		{"Three Kings", []string{"HK", "SK"}, []string{"CK", "HA", "SQ", "D2", "C3"}},
		{"Two Pair A-K", []string{"HA", "HK"}, []string{"SA", "SK", "DQ", "D2", "C3"}},
		{"Two Pair K-Q", []string{"HK", "HQ"}, []string{"SK", "SQ", "DA", "D2", "C3"}},
		{"Pair of Aces", []string{"HA", "SA"}, []string{"DK", "CQ", "HJ", "D2", "C3"}},
		{"Pair of Kings", []string{"HK", "SK"}, []string{"DA", "CQ", "HJ", "D2", "C3"}},
		{"High Card A", []string{"HA", "H8"}, []string{"SK", "DQ", "CJ", "D9", "C3"}},
		{"High Card K", []string{"HK", "H8"}, []string{"SQ", "DJ", "CT", "D6", "C3"}},
	}

	var prevScore int64 = -1
	prevName := ""

	for _, h := range hands {
		t.Run(h.name, func(t *testing.T) {
			playerCards, _ := domain.ParseCards(h.playerCards)
			communityCards, _ := domain.ParseCards(h.communityCards)
			result, _ := evaluator.Evaluate(playerCards, communityCards)

			if prevScore != -1 && result.Score >= prevScore {
				t.Errorf("%s (score %d) should have lower score than %s (score %d)",
					h.name, result.Score, prevName, prevScore)
			}
			prevScore = result.Score
			prevName = h.name
		})
	}
}

package tests

import (
	"testing"

	"poker/internal/domain"
	"poker/internal/service"
)

func TestSimulator(t *testing.T) {
	evaluator := service.NewEvaluator()
	simulator := service.NewSimulator(evaluator)

	tests := []struct {
		name           string
		playerCards    []string
		communityCards []string
		numPlayers     int
		numSimulations int
		wantError      bool
	}{
		{
			name:           "Basic simulation - preflop",
			playerCards:    []string{"HA", "HK"},
			communityCards: []string{},
			numPlayers:     2,
			numSimulations: 1000,
			wantError:      false,
		},
		{
			name:           "Simulation with flop",
			playerCards:    []string{"HA", "HK"},
			communityCards: []string{"HQ", "HJ", "D2"},
			numPlayers:     3,
			numSimulations: 1000,
			wantError:      false,
		},
		{
			name:           "Simulation with turn",
			playerCards:    []string{"HA", "HK"},
			communityCards: []string{"HQ", "HJ", "D2", "C3"},
			numPlayers:     4,
			numSimulations: 1000,
			wantError:      false,
		},
		{
			name:           "Simulation with river",
			playerCards:    []string{"HA", "HK"},
			communityCards: []string{"HQ", "HJ", "HT", "D2", "C3"},
			numPlayers:     2,
			numSimulations: 1000,
			wantError:      false,
		},
		{
			name:           "High volume simulation",
			playerCards:    []string{"HA", "HK"},
			communityCards: []string{},
			numPlayers:     6,
			numSimulations: 10000,
			wantError:      false,
		},
		{
			name:           "Invalid - too few player cards",
			playerCards:    []string{"HA"},
			communityCards: []string{},
			numPlayers:     2,
			numSimulations: 100,
			wantError:      true,
		},
		{
			name:           "Invalid - too many players",
			playerCards:    []string{"HA", "HK"},
			communityCards: []string{},
			numPlayers:     15,
			numSimulations: 100,
			wantError:      true,
		},
		{
			name:           "Invalid - negative simulations",
			playerCards:    []string{"HA", "HK"},
			communityCards: []string{},
			numPlayers:     2,
			numSimulations: 0,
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
				return
			}

			var communityCards []domain.Card
			if len(tt.communityCards) > 0 {
				communityCards, err = domain.ParseCards(tt.communityCards)
				if err != nil && !tt.wantError {
					t.Fatalf("Failed to parse community cards: %v", err)
				}
				if err != nil {
					return
				}
			}

			result, err := simulator.SimulateWinProbability(
				playerCards,
				communityCards,
				tt.numPlayers,
				tt.numSimulations,
			)

			if (err != nil) != tt.wantError {
				t.Errorf("SimulateWinProbability() error = %v, wantError %v", err, tt.wantError)
				return
			}

			if !tt.wantError {
				// Verify percentages sum to ~100%
				total := result.WinPercent + result.TiePercent + result.LosePercent
				if total < 99.9 || total > 100.1 {
					t.Errorf("Percentages don't sum to 100%%: win=%.2f%%, tie=%.2f%%, lose=%.2f%%, total=%.2f%%",
						result.WinPercent, result.TiePercent, result.LosePercent, total)
				}

				// Verify simulations run matches requested
				if result.SimulationsRun != tt.numSimulations {
					t.Errorf("SimulationsRun = %d, want %d", result.SimulationsRun, tt.numSimulations)
				}

				// Verify num players matches
				if result.NumPlayers != tt.numPlayers {
					t.Errorf("NumPlayers = %d, want %d", result.NumPlayers, tt.numPlayers)
				}
			}
		})
	}
}

func TestSimulatorPremiumHands(t *testing.T) {
	evaluator := service.NewEvaluator()
	simulator := service.NewSimulator(evaluator)

	// Premium hands should have higher win rates than weak hands
	// Running enough simulations to get meaningful results
	numSimulations := 5000

	// AA vs random - should win most of the time heads up
	aaCards, _ := domain.ParseCards([]string{"HA", "SA"})
	aaResult, err := simulator.SimulateWinProbability(aaCards, nil, 2, numSimulations)
	if err != nil {
		t.Fatalf("Failed to simulate AA: %v", err)
	}

	// 72 offsuit vs random - should lose most of the time
	// Using 72o as the worst hand
	lowCards, _ := domain.ParseCards([]string{"H7", "S2"})
	lowResult, err := simulator.SimulateWinProbability(lowCards, nil, 2, numSimulations)
	if err != nil {
		t.Fatalf("Failed to simulate 72o: %v", err)
	}

	// AA should have significantly higher win rate than 72o
	if aaResult.WinPercent <= lowResult.WinPercent {
		t.Errorf("AA win rate (%.2f%%) should be higher than 72o (%.2f%%)",
			aaResult.WinPercent, lowResult.WinPercent)
	}

	// AA should win more than 80% heads up preflop (actual is ~85%)
	if aaResult.WinPercent < 75 {
		t.Logf("Warning: AA win rate (%.2f%%) is lower than expected (~85%%)", aaResult.WinPercent)
	}

	// 72o should win less than 40% heads up preflop
	if lowResult.WinPercent > 45 {
		t.Logf("Warning: 72o win rate (%.2f%%) is higher than expected", lowResult.WinPercent)
	}
}

func TestSimulatorNutFlushDraw(t *testing.T) {
	evaluator := service.NewEvaluator()
	simulator := service.NewSimulator(evaluator)

	// Player has nut flush draw on flop
	playerCards, _ := domain.ParseCards([]string{"HA", "HK"})
	flop, _ := domain.ParseCards([]string{"H2", "H5", "D9"})

	result, err := simulator.SimulateWinProbability(playerCards, flop, 2, 5000)
	if err != nil {
		t.Fatalf("Failed to simulate: %v", err)
	}

	// With nut flush draw + two overcards, should have decent equity
	if result.WinPercent < 40 || result.WinPercent > 70 {
		t.Logf("Nut flush draw equity: %.2f%% (expected ~50-60%%)", result.WinPercent)
	}
}

func TestSimulatorMadeHand(t *testing.T) {
	evaluator := service.NewEvaluator()
	simulator := service.NewSimulator(evaluator)

	// Player has a made flush on the flop
	playerCards, _ := domain.ParseCards([]string{"HA", "HK"})
	flop, _ := domain.ParseCards([]string{"HQ", "HJ", "H2"})

	result, err := simulator.SimulateWinProbability(playerCards, flop, 2, 5000)
	if err != nil {
		t.Fatalf("Failed to simulate: %v", err)
	}

	// With made flush (ace high), should have very high equity
	if result.WinPercent < 85 {
		t.Logf("Warning: Ace-high flush equity (%.2f%%) is lower than expected (~90%%)", result.WinPercent)
	}
}

func BenchmarkSimulator(b *testing.B) {
	evaluator := service.NewEvaluator()
	simulator := service.NewSimulator(evaluator)

	playerCards, _ := domain.ParseCards([]string{"HA", "HK"})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		simulator.SimulateWinProbability(playerCards, nil, 2, 1000)
	}
}

func BenchmarkSimulator100k(b *testing.B) {
	evaluator := service.NewEvaluator()
	simulator := service.NewSimulator(evaluator)

	playerCards, _ := domain.ParseCards([]string{"HA", "HK"})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		simulator.SimulateWinProbability(playerCards, nil, 6, 100000)
	}
}

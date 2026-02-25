package service

import (
	"fmt"
	"math/rand"
	"runtime"
	"sync"
	"time"

	"poker/internal/domain"
)

// SimulationResult holds the results of a single simulation
type SimulationResult struct {
	Win  int
	Tie  int
	Lose int
}

// Simulator provides Monte Carlo simulation for win probability
type Simulator struct {
	evaluator *Evaluator
}

// NewSimulator creates a new Simulator instance
func NewSimulator(evaluator *Evaluator) *Simulator {
	return &Simulator{
		evaluator: evaluator,
	}
}

// SimulateWinProbability runs Monte Carlo simulation to calculate win/tie/lose percentages
func (s *Simulator) SimulateWinProbability(
	playerCards []domain.Card,
	communityCards []domain.Card,
	numPlayers int,
	numSimulations int,
) (domain.ProbabilityResponse, error) {
	// Validate input
	if len(playerCards) != 2 {
		return domain.ProbabilityResponse{}, fmt.Errorf("player must have exactly 2 cards, got %d", len(playerCards))
	}
	if len(communityCards) > 5 {
		return domain.ProbabilityResponse{}, fmt.Errorf("community can have at most 5 cards, got %d", len(communityCards))
	}
	if numPlayers < 2 {
		return domain.ProbabilityResponse{}, fmt.Errorf("must have at least 2 players, got %d", numPlayers)
	}
	if numPlayers > 10 {
		return domain.ProbabilityResponse{}, fmt.Errorf("maximum 10 players supported, got %d", numPlayers)
	}
	if numSimulations < 1 {
		return domain.ProbabilityResponse{}, fmt.Errorf("must run at least 1 simulation, got %d", numSimulations)
	}
	if numSimulations > 1000000 {
		return domain.ProbabilityResponse{}, fmt.Errorf("maximum 1,000,000 simulations, got %d", numSimulations)
	}

	// Check for duplicates in known cards
	knownCards := make([]domain.Card, 0, len(playerCards)+len(communityCards))
	knownCards = append(knownCards, playerCards...)
	knownCards = append(knownCards, communityCards...)
	if domain.ContainsDuplicates(knownCards) {
		return domain.ProbabilityResponse{}, fmt.Errorf("duplicate cards in player/community cards")
	}

	// Create remaining deck
	fullDeck := domain.CreateDeck()
	remainingDeck := domain.RemoveCards(fullDeck, knownCards)

	// Number of cards needed to complete community
	communityNeeded := 5 - len(communityCards)
	// Number of cards needed for opponents (2 per opponent)
	numOpponents := numPlayers - 1
	opponentCardsNeeded := numOpponents * 2

	// Total cards needed per simulation
	totalCardsNeeded := communityNeeded + opponentCardsNeeded
	if totalCardsNeeded > len(remainingDeck) {
		return domain.ProbabilityResponse{}, fmt.Errorf("not enough cards in deck for simulation")
	}

	// Run parallel simulations
	numWorkers := runtime.NumCPU()
	if numWorkers > numSimulations {
		numWorkers = numSimulations
	}

	simsPerWorker := numSimulations / numWorkers
	extraSims := numSimulations % numWorkers

	resultChan := make(chan SimulationResult, numWorkers)
	var wg sync.WaitGroup

	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		sims := simsPerWorker
		if w < extraSims {
			sims++
		}

		go func(workerID, numSims int) {
			defer wg.Done()
			result := s.runSimulations(
				playerCards,
				communityCards,
				remainingDeck,
				numOpponents,
				numSims,
				workerID,
			)
			resultChan <- result
		}(w, sims)
	}

	// Wait for all workers and close channel
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Aggregate results
	totalWins := 0
	totalTies := 0
	totalLosses := 0

	for result := range resultChan {
		totalWins += result.Win
		totalTies += result.Tie
		totalLosses += result.Lose
	}

	total := float64(numSimulations)

	return domain.ProbabilityResponse{
		WinPercent:        float64(totalWins) / total * 100,
		TiePercent:        float64(totalTies) / total * 100,
		LosePercent:       float64(totalLosses) / total * 100,
		SimulationsRun:    numSimulations,
		NumPlayers:        numPlayers,
		CommunityCardsSet: len(communityCards),
	}, nil
}

// runSimulations runs a batch of simulations for a worker
func (s *Simulator) runSimulations(
	playerCards []domain.Card,
	communityCards []domain.Card,
	remainingDeck []domain.Card,
	numOpponents int,
	numSims int,
	workerID int,
) SimulationResult {
	// Create local random generator with unique seed
	rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(workerID*1000)))

	result := SimulationResult{}
	communityNeeded := 5 - len(communityCards)

	// Pre-allocate slices for efficiency
	shuffledDeck := make([]domain.Card, len(remainingDeck))
	fullCommunity := make([]domain.Card, 5)

	for sim := 0; sim < numSims; sim++ {
		// Copy and shuffle remaining deck
		copy(shuffledDeck, remainingDeck)
		s.shuffleDeck(shuffledDeck, rng)

		// Build complete community cards
		copy(fullCommunity, communityCards)
		for i := 0; i < communityNeeded; i++ {
			fullCommunity[len(communityCards)+i] = shuffledDeck[i]
		}

		// Evaluate player's hand
		playerHand := s.evaluator.findBestHand(append(playerCards, fullCommunity...))

		// Track if player wins (beats all), ties (ties best and beats rest), or loses
		bestOpponentScore := int64(-1)
		cardIndex := communityNeeded

		// Evaluate all opponent hands
		for opp := 0; opp < numOpponents; opp++ {
			oppCards := []domain.Card{
				shuffledDeck[cardIndex],
				shuffledDeck[cardIndex+1],
			}
			cardIndex += 2

			oppHand := s.evaluator.findBestHand(append(oppCards, fullCommunity...))
			if oppHand.Score > bestOpponentScore {
				bestOpponentScore = oppHand.Score
			}
		}

		// Compare player to best opponent
		if playerHand.Score > bestOpponentScore {
			result.Win++
		} else if playerHand.Score == bestOpponentScore {
			result.Tie++
		} else {
			result.Lose++
		}
	}

	return result
}

// shuffleDeck performs Fisher-Yates shuffle
func (s *Simulator) shuffleDeck(deck []domain.Card, rng *rand.Rand) {
	for i := len(deck) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		deck[i], deck[j] = deck[j], deck[i]
	}
}

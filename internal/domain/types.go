package domain

// EvaluateRequest represents a request to evaluate a hand
type EvaluateRequest struct {
	PlayerCards    []string `json:"player_cards"`
	CommunityCards []string `json:"community_cards"`
}

// EvaluateResponse represents the response from evaluating a hand
type EvaluateResponse struct {
	BestHand    []string `json:"best_hand"`
	Category    int      `json:"category"`
	CategoryStr string   `json:"category_name"`
	Score       int64    `json:"score"`
	Kickers     []int    `json:"kickers"`
	Description string   `json:"description"`
}

// CompareRequest represents a request to compare two hands
type CompareRequest struct {
	Player1Cards   []string `json:"player1_cards"`
	Player2Cards   []string `json:"player2_cards"`
	CommunityCards []string `json:"community_cards"`
}

// PlayerHandResult represents a player's hand result for comparison
type PlayerHandResult struct {
	BestHand    []string `json:"best_hand"`
	Category    int      `json:"category"`
	CategoryStr string   `json:"category_name"`
	Score       int64    `json:"score"`
	Description string   `json:"description"`
}

// CompareResponse represents the response from comparing two hands
type CompareResponse struct {
	Player1     PlayerHandResult `json:"player1"`
	Player2     PlayerHandResult `json:"player2"`
	Winner      string           `json:"winner"` // "player1", "player2", or "tie"
	Explanation string           `json:"explanation"`
}

// ProbabilityRequest represents a request for Monte Carlo simulation
type ProbabilityRequest struct {
	PlayerCards    []string `json:"player_cards"`
	CommunityCards []string `json:"community_cards"`
	NumPlayers     int      `json:"num_players"`
	NumSimulations int      `json:"num_simulations"`
}

// ProbabilityResponse represents the response from Monte Carlo simulation
type ProbabilityResponse struct {
	WinPercent        float64 `json:"win_percent"`
	TiePercent        float64 `json:"tie_percent"`
	LosePercent       float64 `json:"lose_percent"`
	SimulationsRun    int     `json:"simulations_run"`
	NumPlayers        int     `json:"num_players"`
	CommunityCardsSet int     `json:"community_cards_known"`
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
}

// Convert HandResult to EvaluateResponse
func ToEvaluateResponse(hr HandResult) EvaluateResponse {
	bestHand := make([]string, len(hr.BestCards))
	for i, c := range hr.BestCards {
		bestHand[i] = c.String()
	}
	return EvaluateResponse{
		BestHand:    bestHand,
		Category:    int(hr.Category),
		CategoryStr: hr.CategoryStr,
		Score:       hr.Score,
		Kickers:     hr.Kickers,
		Description: hr.Description,
	}
}

// Convert HandResult to PlayerHandResult
func ToPlayerHandResult(hr HandResult) PlayerHandResult {
	bestHand := make([]string, len(hr.BestCards))
	for i, c := range hr.BestCards {
		bestHand[i] = c.String()
	}
	return PlayerHandResult{
		BestHand:    bestHand,
		Category:    int(hr.Category),
		CategoryStr: hr.CategoryStr,
		Score:       hr.Score,
		Description: hr.Description,
	}
}

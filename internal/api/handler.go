package api

import (
	"encoding/json"
	"net/http"

	"poker/internal/domain"
	"poker/internal/service"
)

const version = "1.0.0"

// Handler handles all API requests
type Handler struct {
	evaluator  *service.Evaluator
	comparator *service.Comparator
	simulator  *service.Simulator
}

// NewHandler creates a new Handler instance
func NewHandler(
	evaluator *service.Evaluator,
	comparator *service.Comparator,
	simulator *service.Simulator,
) *Handler {
	return &Handler{
		evaluator:  evaluator,
		comparator: comparator,
		simulator:  simulator,
	}
}

// Health handles GET /api/v1/health
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	response := domain.HealthResponse{
		Status:  "healthy",
		Version: version,
	}
	writeJSON(w, http.StatusOK, response)
}

// Evaluate handles POST /api/v1/evaluate
func (h *Handler) Evaluate(w http.ResponseWriter, r *http.Request) {
	var req domain.EvaluateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON", err.Error())
		return
	}

	// Validate request
	if len(req.PlayerCards) != 2 {
		writeError(w, http.StatusBadRequest, "Invalid request", "player_cards must contain exactly 2 cards")
		return
	}
	if len(req.CommunityCards) != 5 {
		writeError(w, http.StatusBadRequest, "Invalid request", "community_cards must contain exactly 5 cards")
		return
	}

	// Parse cards
	playerCards, err := domain.ParseCards(req.PlayerCards)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid player cards", err.Error())
		return
	}

	communityCards, err := domain.ParseCards(req.CommunityCards)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid community cards", err.Error())
		return
	}

	// Evaluate hand
	result, err := h.evaluator.Evaluate(playerCards, communityCards)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Evaluation failed", err.Error())
		return
	}

	response := domain.ToEvaluateResponse(result)
	writeJSON(w, http.StatusOK, response)
}

// Compare handles POST /api/v1/compare
func (h *Handler) Compare(w http.ResponseWriter, r *http.Request) {
	var req domain.CompareRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON", err.Error())
		return
	}

	// Validate request
	if len(req.Player1Cards) != 2 {
		writeError(w, http.StatusBadRequest, "Invalid request", "player1_cards must contain exactly 2 cards")
		return
	}
	if len(req.Player2Cards) != 2 {
		writeError(w, http.StatusBadRequest, "Invalid request", "player2_cards must contain exactly 2 cards")
		return
	}
	if len(req.CommunityCards) != 5 {
		writeError(w, http.StatusBadRequest, "Invalid request", "community_cards must contain exactly 5 cards")
		return
	}

	// Parse cards
	player1Cards, err := domain.ParseCards(req.Player1Cards)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid player1 cards", err.Error())
		return
	}

	player2Cards, err := domain.ParseCards(req.Player2Cards)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid player2 cards", err.Error())
		return
	}

	communityCards, err := domain.ParseCards(req.CommunityCards)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid community cards", err.Error())
		return
	}

	// Compare hands
	response, err := h.comparator.Compare(player1Cards, player2Cards, communityCards)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Comparison failed", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, response)
}

// Probability handles POST /api/v1/probability
func (h *Handler) Probability(w http.ResponseWriter, r *http.Request) {
	var req domain.ProbabilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON", err.Error())
		return
	}

	// Validate request
	if len(req.PlayerCards) != 2 {
		writeError(w, http.StatusBadRequest, "Invalid request", "player_cards must contain exactly 2 cards")
		return
	}
	if len(req.CommunityCards) > 5 {
		writeError(w, http.StatusBadRequest, "Invalid request", "community_cards can have at most 5 cards")
		return
	}
	if req.NumPlayers < 2 {
		req.NumPlayers = 2 // Default to heads up
	}
	if req.NumSimulations < 1 {
		req.NumSimulations = 10000 // Default simulations
	}

	// Parse cards
	playerCards, err := domain.ParseCards(req.PlayerCards)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid player cards", err.Error())
		return
	}

	var communityCards []domain.Card
	if len(req.CommunityCards) > 0 {
		communityCards, err = domain.ParseCards(req.CommunityCards)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid community cards", err.Error())
			return
		}
	}

	// Run simulation
	response, err := h.simulator.SimulateWinProbability(
		playerCards,
		communityCards,
		req.NumPlayers,
		req.NumSimulations,
	)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Simulation failed", err.Error())
		return
	}

	writeJSON(w, http.StatusOK, response)
}

// writeJSON writes a JSON response
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// writeError writes a JSON error response
func writeError(w http.ResponseWriter, status int, err string, details string) {
	response := domain.ErrorResponse{
		Error:   err,
		Details: details,
	}
	writeJSON(w, status, response)
}

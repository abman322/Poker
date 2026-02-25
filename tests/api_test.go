package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"poker/internal/api"
	"poker/internal/domain"
	"poker/internal/service"
)

func setupTestHandler() http.Handler {
	evaluator := service.NewEvaluator()
	comparator := service.NewComparator(evaluator)
	simulator := service.NewSimulator(evaluator)
	handler := api.NewHandler(evaluator, comparator, simulator)
	return api.NewRouter(handler)
}

func TestHealthEndpoint(t *testing.T) {
	router := setupTestHandler()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Health check returned status %d, want %d", w.Code, http.StatusOK)
	}

	var response domain.HealthResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response.Status != "healthy" {
		t.Errorf("Health status = %s, want healthy", response.Status)
	}
}

func TestEvaluateEndpoint(t *testing.T) {
	router := setupTestHandler()

	tests := []struct {
		name       string
		request    domain.EvaluateRequest
		wantStatus int
		wantHand   string
	}{
		{
			name: "Valid Royal Flush",
			request: domain.EvaluateRequest{
				PlayerCards:    []string{"HA", "HK"},
				CommunityCards: []string{"HQ", "HJ", "HT", "D2", "C3"},
			},
			wantStatus: http.StatusOK,
			wantHand:   "Royal Flush",
		},
		{
			name: "Valid Pair",
			request: domain.EvaluateRequest{
				PlayerCards:    []string{"HA", "HK"},
				CommunityCards: []string{"SA", "D2", "C3", "S5", "D7"},
			},
			wantStatus: http.StatusOK,
			wantHand:   "One Pair",
		},
		{
			name: "Invalid - too few player cards",
			request: domain.EvaluateRequest{
				PlayerCards:    []string{"HA"},
				CommunityCards: []string{"HQ", "HJ", "HT", "D2", "C3"},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "Invalid - too few community cards",
			request: domain.EvaluateRequest{
				PlayerCards:    []string{"HA", "HK"},
				CommunityCards: []string{"HQ", "HJ", "HT", "D2"},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "Invalid card format",
			request: domain.EvaluateRequest{
				PlayerCards:    []string{"XX", "HK"},
				CommunityCards: []string{"HQ", "HJ", "HT", "D2", "C3"},
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.request)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/evaluate", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("Evaluate returned status %d, want %d", w.Code, tt.wantStatus)
			}

			if tt.wantStatus == http.StatusOK {
				var response domain.EvaluateResponse
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("Failed to decode response: %v", err)
				}

				if response.CategoryStr != tt.wantHand {
					t.Errorf("Category = %s, want %s", response.CategoryStr, tt.wantHand)
				}
			}
		})
	}
}

func TestCompareEndpoint(t *testing.T) {
	router := setupTestHandler()

	tests := []struct {
		name       string
		request    domain.CompareRequest
		wantStatus int
		wantWinner string
	}{
		{
			name: "Player1 wins with Royal Flush",
			request: domain.CompareRequest{
				Player1Cards:   []string{"HA", "HK"},
				Player2Cards:   []string{"D2", "D3"},
				CommunityCards: []string{"HQ", "HJ", "HT", "S5", "C7"},
			},
			wantStatus: http.StatusOK,
			wantWinner: "player1",
		},
		{
			name: "Player2 wins with higher pair",
			request: domain.CompareRequest{
				Player1Cards:   []string{"H2", "H3"},
				Player2Cards:   []string{"HA", "HK"},
				CommunityCards: []string{"SA", "D5", "C7", "S9", "DJ"},
			},
			wantStatus: http.StatusOK,
			wantWinner: "player2",
		},
		{
			name: "Tie - both play the board",
			request: domain.CompareRequest{
				Player1Cards:   []string{"H2", "H3"},
				Player2Cards:   []string{"D2", "D3"},
				CommunityCards: []string{"SA", "SK", "SQ", "SJ", "ST"},
			},
			wantStatus: http.StatusOK,
			wantWinner: "tie",
		},
		{
			name: "Invalid - duplicate cards",
			request: domain.CompareRequest{
				Player1Cards:   []string{"HA", "HK"},
				Player2Cards:   []string{"HA", "D3"},
				CommunityCards: []string{"HQ", "HJ", "HT", "S5", "C7"},
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.request)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/compare", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("Compare returned status %d, want %d", w.Code, tt.wantStatus)
			}

			if tt.wantStatus == http.StatusOK {
				var response domain.CompareResponse
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("Failed to decode response: %v", err)
				}

				if response.Winner != tt.wantWinner {
					t.Errorf("Winner = %s, want %s", response.Winner, tt.wantWinner)
				}
			}
		})
	}
}

func TestProbabilityEndpoint(t *testing.T) {
	router := setupTestHandler()

	tests := []struct {
		name       string
		request    domain.ProbabilityRequest
		wantStatus int
	}{
		{
			name: "Valid preflop simulation",
			request: domain.ProbabilityRequest{
				PlayerCards:    []string{"HA", "HK"},
				CommunityCards: []string{},
				NumPlayers:     2,
				NumSimulations: 100,
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "Valid flop simulation",
			request: domain.ProbabilityRequest{
				PlayerCards:    []string{"HA", "HK"},
				CommunityCards: []string{"HQ", "HJ", "D2"},
				NumPlayers:     3,
				NumSimulations: 100,
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "Invalid - too few player cards",
			request: domain.ProbabilityRequest{
				PlayerCards:    []string{"HA"},
				CommunityCards: []string{},
				NumPlayers:     2,
				NumSimulations: 100,
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.request)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/probability", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("Probability returned status %d, want %d", w.Code, tt.wantStatus)
			}

			if tt.wantStatus == http.StatusOK {
				var response domain.ProbabilityResponse
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("Failed to decode response: %v", err)
				}

				// Verify percentages sum to ~100%
				total := response.WinPercent + response.TiePercent + response.LosePercent
				if total < 99.9 || total > 100.1 {
					t.Errorf("Percentages don't sum to 100%%: %.2f%%", total)
				}
			}
		})
	}
}

func TestCORSHeaders(t *testing.T) {
	router := setupTestHandler()

	// Test preflight request
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/evaluate", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("Preflight returned status %d, want %d", w.Code, http.StatusNoContent)
	}

	// Check CORS headers
	if w.Header().Get("Access-Control-Allow-Methods") == "" {
		t.Error("Missing Access-Control-Allow-Methods header")
	}

	if w.Header().Get("Access-Control-Allow-Headers") == "" {
		t.Error("Missing Access-Control-Allow-Headers header")
	}
}

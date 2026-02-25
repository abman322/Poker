# Texas Hold'em Poker Hand Evaluator & Probability Calculator

A production-ready poker hand evaluation system with a Go backend and Flutter Web frontend.

## 🎴 Features

- **Hand Evaluation**: Evaluate any 7-card combination (2 hole cards + 5 community cards)
- **Hand Comparison**: Compare two players' hands with detailed explanations
- **Monte Carlo Simulation**: Calculate win/tie/lose probabilities with parallel processing
- **Beautiful UI**: Responsive poker-themed Flutter Web interface

## 📁 Project Structure

```
Poker/
├── cmd/server/main.go          # Backend entry point
├── internal/
│   ├── domain/                 # Domain models
│   │   ├── card.go            # Card and deck types
│   │   ├── hand.go            # Hand categories and results
│   │   └── types.go           # API request/response types
│   ├── service/               # Business logic
│   │   ├── evaluator.go       # Hand evaluation
│   │   ├── comparator.go      # Hand comparison
│   │   └── simulator.go       # Monte Carlo simulation
│   └── api/                   # REST API
│       ├── handler.go         # Request handlers
│       └── router.go          # Routing + CORS
├── tests/                     # Unit tests
├── go.mod                     # Go module
├── Dockerfile                 # Multi-stage Docker build
├── cloudbuild.yaml           # Google Cloud Build config
└── frontend/                  # Flutter Web app
    ├── lib/
    │   ├── main.dart
    │   ├── models/
    │   ├── providers/
    │   ├── screens/
    │   ├── services/
    │   ├── theme/
    │   └── widgets/
    ├── web/
    ├── pubspec.yaml
    └── firebase.json
```

## 🎴 Card Format

Cards are represented as 2-character strings:

**First character (Suit):**

- `H` - Hearts ♥
- `S` - Spades ♠
- `C` - Clubs ♣
- `D` - Diamonds ♦

**Second character (Rank):**

- `2-9` - Number cards
- `T` - Ten
- `J` - Jack
- `Q` - Queen
- `K` - King
- `A` - Ace

**Examples:** `HA` (Ace of Hearts), `S7` (Seven of Spades), `CT` (Ten of Clubs)

## 🌐 REST API

Base URL: `/api/v1`

### GET /health

Health check endpoint.

**Response:**

```json
{
  "status": "healthy",
  "version": "1.0.0"
}
```

### POST /evaluate

Evaluate the best 5-card hand from 7 cards.

**Request:**

```json
{
  "player_cards": ["HA", "HK"],
  "community_cards": ["HQ", "HJ", "HT", "D2", "C3"]
}
```

**Response:**

```json
{
  "best_hand": ["HA", "HK", "HQ", "HJ", "HT"],
  "category": 10,
  "category_name": "Royal Flush",
  "score": 10485774,
  "kickers": [14],
  "description": "Royal Flush of Hearts"
}
```

### POST /compare

Compare two players' hands.

**Request:**

```json
{
  "player1_cards": ["HA", "HK"],
  "player2_cards": ["D2", "D3"],
  "community_cards": ["HQ", "HJ", "HT", "S5", "C7"]
}
```

**Response:**

```json
{
  "player1": {
    "best_hand": ["HA", "HK", "HQ", "HJ", "HT"],
    "category": 10,
    "category_name": "Royal Flush",
    "score": 10485774,
    "description": "Royal Flush of Hearts"
  },
  "player2": {
    "best_hand": ["HQ", "HJ", "HT", "C7", "S5"],
    "category": 1,
    "category_name": "High Card",
    "score": 1282895,
    "description": "High Card, Queen"
  },
  "winner": "player1",
  "explanation": "Player 1 wins with Royal Flush of Hearts over High Card, Queen"
}
```

### POST /probability

Calculate win probability using Monte Carlo simulation.

**Request:**

```json
{
  "player_cards": ["HA", "HK"],
  "community_cards": [],
  "num_players": 6,
  "num_simulations": 100000
}
```

**Response:**

```json
{
  "win_percent": 25.34,
  "tie_percent": 2.15,
  "lose_percent": 72.51,
  "simulations_run": 100000,
  "num_players": 6,
  "community_cards_known": 0
}
```

## 🖥️ Local Development

### Backend

```bash
# Navigate to project root
cd Poker

# Install dependencies
go mod download

# Run tests
go test ./tests/... -v

# Run server
go run ./cmd/server/main.go
```

The server starts on port 8080 by default. Set `PORT` environment variable to change.

### Frontend

```bash
# Navigate to frontend
cd Poker/frontend

# Get dependencies
flutter pub get

# Run in Chrome
flutter run -d chrome

# Build for production
flutter build web --dart-define=API_BASE_URL=https://your-api-url.com
```

## 🐳 Docker

Build and run locally:

```bash
# Build image
docker build -t poker-api .

# Run container
docker run -p 8080:8080 poker-api
```

## ☁️ Google Cloud Deployment

### Prerequisites

1. Install [Google Cloud SDK](https://cloud.google.com/sdk/docs/install)
2. Install [Firebase CLI](https://firebase.google.com/docs/cli)
3. Create a GCP project and enable required APIs

### Backend Deployment (Cloud Run)

#### Option 1: Using Cloud Build (Recommended)

```bash
# Authenticate
gcloud auth login

# Set project
gcloud config set project YOUR_PROJECT_ID

# Enable required APIs
gcloud services enable cloudbuild.googleapis.com
gcloud services enable run.googleapis.com
gcloud services enable containerregistry.googleapis.com

# Submit build
gcloud builds submit --config cloudbuild.yaml

# Your API will be available at:
# https://poker-api-XXXXX-uc.a.run.app
```

#### Option 2: Manual Deployment

```bash
# Build and push image
gcloud builds submit --tag gcr.io/YOUR_PROJECT_ID/poker-api

# Deploy to Cloud Run
gcloud run deploy poker-api \
  --image gcr.io/YOUR_PROJECT_ID/poker-api \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated \
  --set-env-vars "CORS_ORIGINS=*" \
  --memory 512Mi \
  --cpu 1 \
  --min-instances 0 \
  --max-instances 10
```

### Frontend Deployment (Firebase Hosting)

```bash
cd frontend

# Login to Firebase
firebase login

# Initialize Firebase (select Hosting)
firebase init hosting

# Build Flutter web app with production API URL
flutter build web --dart-define=API_BASE_URL=https://poker-api-XXXXX-uc.a.run.app

# Deploy to Firebase
firebase deploy --only hosting

# Your frontend will be available at:
# https://YOUR_PROJECT_ID.web.app
```

## ⚙️ Configuration

### Environment Variables

**Backend:**
| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `CORS_ORIGINS` | Comma-separated allowed origins | `*` |

**Frontend:**
| Variable | Description | Default |
|----------|-------------|---------|
| `API_BASE_URL` | Backend API URL | `http://localhost:8080` |

### CORS Configuration

For production, set specific origins:

```bash
gcloud run services update poker-api \
  --set-env-vars "CORS_ORIGINS=https://your-app.web.app,https://your-domain.com"
```

## 📊 Scaling

### Backend Auto-scaling

Cloud Run automatically scales based on traffic. Adjust settings:

```bash
# Set min/max instances
gcloud run services update poker-api \
  --min-instances 1 \
  --max-instances 100

# Increase memory/CPU for heavy simulations
gcloud run services update poker-api \
  --memory 2Gi \
  --cpu 2
```

### Monte Carlo Performance

The simulator uses parallel goroutines (based on CPU cores). For 100k+ simulations:

- Set higher CPU allocation (2-4 cores)
- Set higher memory (1-2 GB)
- Consider breaking large simulations into batches

## 🧪 Testing

Run all tests:

```bash
go test ./tests/... -v
```

Run benchmarks:

```bash
go test ./tests/... -bench=. -benchmem
```

Example benchmark output:

```
BenchmarkSimulator-8        1000    1050000 ns/op    45000 B/op    500 allocs/op
BenchmarkSimulator100k-8       5  220000000 ns/op  1500000 B/op  15000 allocs/op
```

## 🃏 Hand Rankings

| Rank | Hand            | Description                         |
| ---- | --------------- | ----------------------------------- |
| 10   | Royal Flush     | A-K-Q-J-T of same suit              |
| 9    | Straight Flush  | Five consecutive cards of same suit |
| 8    | Four of a Kind  | Four cards of same rank             |
| 7    | Full House      | Three of a kind + pair              |
| 6    | Flush           | Five cards of same suit             |
| 5    | Straight        | Five consecutive cards              |
| 4    | Three of a Kind | Three cards of same rank            |
| 3    | Two Pairs       | Two different pairs                 |
| 2    | One Pair        | Two cards of same rank              |
| 1    | High Card       | No matching cards                   |

## 📝 API Examples

### cURL Examples

```bash
# Health check
curl http://localhost:8080/api/v1/health

# Evaluate hand
curl -X POST http://localhost:8080/api/v1/evaluate \
  -H "Content-Type: application/json" \
  -d '{"player_cards":["HA","HK"],"community_cards":["HQ","HJ","HT","D2","C3"]}'

# Compare hands
curl -X POST http://localhost:8080/api/v1/compare \
  -H "Content-Type: application/json" \
  -d '{"player1_cards":["HA","SA"],"player2_cards":["HK","SK"],"community_cards":["CA","DA","HQ","D2","C3"]}'

# Calculate probability
curl -X POST http://localhost:8080/api/v1/probability \
  -H "Content-Type: application/json" \
  -d '{"player_cards":["HA","HK"],"community_cards":[],"num_players":6,"num_simulations":10000}'
```

## 📜 License

MIT License

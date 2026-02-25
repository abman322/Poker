import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../services/api_service.dart';
import '../models/models.dart';

// Environment configuration
const String defaultApiUrl = String.fromEnvironment(
  'API_BASE_URL',
  defaultValue: 'http://localhost:8080',
);

// API Service Provider
final apiServiceProvider = Provider<ApiService>((ref) {
  return ApiService(baseUrl: defaultApiUrl);
});

// Evaluate state
class EvaluateState {
  final List<PokerCard> playerCards;
  final List<PokerCard> communityCards;
  final EvaluateResponse? result;
  final bool isLoading;
  final String? error;

  EvaluateState({
    this.playerCards = const [],
    this.communityCards = const [],
    this.result,
    this.isLoading = false,
    this.error,
  });

  EvaluateState copyWith({
    List<PokerCard>? playerCards,
    List<PokerCard>? communityCards,
    EvaluateResponse? result,
    bool? isLoading,
    String? error,
  }) {
    return EvaluateState(
      playerCards: playerCards ?? this.playerCards,
      communityCards: communityCards ?? this.communityCards,
      result: result ?? this.result,
      isLoading: isLoading ?? this.isLoading,
      error: error,
    );
  }
}

class EvaluateNotifier extends StateNotifier<EvaluateState> {
  final ApiService _apiService;

  EvaluateNotifier(this._apiService) : super(EvaluateState());

  void setPlayerCards(List<PokerCard> cards) {
    state = state.copyWith(playerCards: cards, result: null, error: null);
  }

  void setCommunityCards(List<PokerCard> cards) {
    state = state.copyWith(communityCards: cards, result: null, error: null);
  }

  void addPlayerCard(PokerCard PokerCard) {
    if (state.playerCards.length < 2 && !_cardExists(PokerCard)) {
      state = state.copyWith(
        playerCards: [...state.playerCards, PokerCard],
        result: null,
        error: null,
      );
    }
  }

  void removePlayerCard(int index) {
    final cards = List<PokerCard>.from(state.playerCards);
    if (index < cards.length) {
      cards.removeAt(index);
      state = state.copyWith(playerCards: cards, result: null, error: null);
    }
  }

  void addCommunityCard(PokerCard PokerCard) {
    if (state.communityCards.length < 5 && !_cardExists(PokerCard)) {
      state = state.copyWith(
        communityCards: [...state.communityCards, PokerCard],
        result: null,
        error: null,
      );
    }
  }

  void removeCommunityCard(int index) {
    final cards = List<PokerCard>.from(state.communityCards);
    if (index < cards.length) {
      cards.removeAt(index);
      state = state.copyWith(communityCards: cards, result: null, error: null);
    }
  }

  bool _cardExists(PokerCard PokerCard) {
    return state.playerCards.any((c) => c.code == PokerCard.code) ||
        state.communityCards.any((c) => c.code == PokerCard.code);
  }

  Future<void> evaluate() async {
    if (state.playerCards.length != 2) {
      state = state.copyWith(error: 'Please select exactly 2 player cards');
      return;
    }
    if (state.communityCards.length != 5) {
      state = state.copyWith(error: 'Please select exactly 5 community cards');
      return;
    }

    state = state.copyWith(isLoading: true, error: null);

    try {
      final result = await _apiService.evaluate(
        playerCards: state.playerCards.map((c) => c.code).toList(),
        communityCards: state.communityCards.map((c) => c.code).toList(),
      );
      state = state.copyWith(result: result, isLoading: false);
    } catch (e) {
      state = state.copyWith(error: e.toString(), isLoading: false);
    }
  }

  void reset() {
    state = EvaluateState();
  }
}

final evaluateProvider = StateNotifierProvider<EvaluateNotifier, EvaluateState>(
  (ref) {
    return EvaluateNotifier(ref.watch(apiServiceProvider));
  },
);

// Compare state
class CompareState {
  final List<PokerCard> player1Cards;
  final List<PokerCard> player2Cards;
  final List<PokerCard> communityCards;
  final CompareResponse? result;
  final bool isLoading;
  final String? error;

  CompareState({
    this.player1Cards = const [],
    this.player2Cards = const [],
    this.communityCards = const [],
    this.result,
    this.isLoading = false,
    this.error,
  });

  CompareState copyWith({
    List<PokerCard>? player1Cards,
    List<PokerCard>? player2Cards,
    List<PokerCard>? communityCards,
    CompareResponse? result,
    bool? isLoading,
    String? error,
  }) {
    return CompareState(
      player1Cards: player1Cards ?? this.player1Cards,
      player2Cards: player2Cards ?? this.player2Cards,
      communityCards: communityCards ?? this.communityCards,
      result: result ?? this.result,
      isLoading: isLoading ?? this.isLoading,
      error: error,
    );
  }
}

class CompareNotifier extends StateNotifier<CompareState> {
  final ApiService _apiService;

  CompareNotifier(this._apiService) : super(CompareState());

  bool _cardExists(PokerCard PokerCard) {
    return state.player1Cards.any((c) => c.code == PokerCard.code) ||
        state.player2Cards.any((c) => c.code == PokerCard.code) ||
        state.communityCards.any((c) => c.code == PokerCard.code);
  }

  void addPlayer1Card(PokerCard PokerCard) {
    if (state.player1Cards.length < 2 && !_cardExists(PokerCard)) {
      state = state.copyWith(
        player1Cards: [...state.player1Cards, PokerCard],
        result: null,
        error: null,
      );
    }
  }

  void removePlayer1Card(int index) {
    final cards = List<PokerCard>.from(state.player1Cards);
    if (index < cards.length) {
      cards.removeAt(index);
      state = state.copyWith(player1Cards: cards, result: null, error: null);
    }
  }

  void addPlayer2Card(PokerCard PokerCard) {
    if (state.player2Cards.length < 2 && !_cardExists(PokerCard)) {
      state = state.copyWith(
        player2Cards: [...state.player2Cards, PokerCard],
        result: null,
        error: null,
      );
    }
  }

  void removePlayer2Card(int index) {
    final cards = List<PokerCard>.from(state.player2Cards);
    if (index < cards.length) {
      cards.removeAt(index);
      state = state.copyWith(player2Cards: cards, result: null, error: null);
    }
  }

  void addCommunityCard(PokerCard PokerCard) {
    if (state.communityCards.length < 5 && !_cardExists(PokerCard)) {
      state = state.copyWith(
        communityCards: [...state.communityCards, PokerCard],
        result: null,
        error: null,
      );
    }
  }

  void removeCommunityCard(int index) {
    final cards = List<PokerCard>.from(state.communityCards);
    if (index < cards.length) {
      cards.removeAt(index);
      state = state.copyWith(communityCards: cards, result: null, error: null);
    }
  }

  Future<void> compare() async {
    if (state.player1Cards.length != 2) {
      state = state.copyWith(
        error: 'Please select exactly 2 cards for Player 1',
      );
      return;
    }
    if (state.player2Cards.length != 2) {
      state = state.copyWith(
        error: 'Please select exactly 2 cards for Player 2',
      );
      return;
    }
    if (state.communityCards.length != 5) {
      state = state.copyWith(error: 'Please select exactly 5 community cards');
      return;
    }

    state = state.copyWith(isLoading: true, error: null);

    try {
      final result = await _apiService.compare(
        player1Cards: state.player1Cards.map((c) => c.code).toList(),
        player2Cards: state.player2Cards.map((c) => c.code).toList(),
        communityCards: state.communityCards.map((c) => c.code).toList(),
      );
      state = state.copyWith(result: result, isLoading: false);
    } catch (e) {
      state = state.copyWith(error: e.toString(), isLoading: false);
    }
  }

  void reset() {
    state = CompareState();
  }
}

final compareProvider = StateNotifierProvider<CompareNotifier, CompareState>((
  ref,
) {
  return CompareNotifier(ref.watch(apiServiceProvider));
});

// Probability state
class ProbabilityState {
  final List<PokerCard> playerCards;
  final List<PokerCard> communityCards;
  final int numPlayers;
  final int numSimulations;
  final ProbabilityResponse? result;
  final bool isLoading;
  final String? error;

  ProbabilityState({
    this.playerCards = const [],
    this.communityCards = const [],
    this.numPlayers = 2,
    this.numSimulations = 10000,
    this.result,
    this.isLoading = false,
    this.error,
  });

  ProbabilityState copyWith({
    List<PokerCard>? playerCards,
    List<PokerCard>? communityCards,
    int? numPlayers,
    int? numSimulations,
    ProbabilityResponse? result,
    bool? isLoading,
    String? error,
  }) {
    return ProbabilityState(
      playerCards: playerCards ?? this.playerCards,
      communityCards: communityCards ?? this.communityCards,
      numPlayers: numPlayers ?? this.numPlayers,
      numSimulations: numSimulations ?? this.numSimulations,
      result: result ?? this.result,
      isLoading: isLoading ?? this.isLoading,
      error: error,
    );
  }
}

class ProbabilityNotifier extends StateNotifier<ProbabilityState> {
  final ApiService _apiService;

  ProbabilityNotifier(this._apiService) : super(ProbabilityState());

  bool _cardExists(PokerCard PokerCard) {
    return state.playerCards.any((c) => c.code == PokerCard.code) ||
        state.communityCards.any((c) => c.code == PokerCard.code);
  }

  void addPlayerCard(PokerCard PokerCard) {
    if (state.playerCards.length < 2 && !_cardExists(PokerCard)) {
      state = state.copyWith(
        playerCards: [...state.playerCards, PokerCard],
        result: null,
        error: null,
      );
    }
  }

  void removePlayerCard(int index) {
    final cards = List<PokerCard>.from(state.playerCards);
    if (index < cards.length) {
      cards.removeAt(index);
      state = state.copyWith(playerCards: cards, result: null, error: null);
    }
  }

  void addCommunityCard(PokerCard PokerCard) {
    if (state.communityCards.length < 5 && !_cardExists(PokerCard)) {
      state = state.copyWith(
        communityCards: [...state.communityCards, PokerCard],
        result: null,
        error: null,
      );
    }
  }

  void removeCommunityCard(int index) {
    final cards = List<PokerCard>.from(state.communityCards);
    if (index < cards.length) {
      cards.removeAt(index);
      state = state.copyWith(communityCards: cards, result: null, error: null);
    }
  }

  void setNumPlayers(int num) {
    state = state.copyWith(numPlayers: num, result: null, error: null);
  }

  void setNumSimulations(int num) {
    state = state.copyWith(numSimulations: num, result: null, error: null);
  }

  Future<void> calculate() async {
    if (state.playerCards.length != 2) {
      state = state.copyWith(error: 'Please select exactly 2 player cards');
      return;
    }

    state = state.copyWith(isLoading: true, error: null);

    try {
      final result = await _apiService.probability(
        playerCards: state.playerCards.map((c) => c.code).toList(),
        communityCards: state.communityCards.map((c) => c.code).toList(),
        numPlayers: state.numPlayers,
        numSimulations: state.numSimulations,
      );
      state = state.copyWith(result: result, isLoading: false);
    } catch (e) {
      state = state.copyWith(error: e.toString(), isLoading: false);
    }
  }

  void reset() {
    state = ProbabilityState();
  }
}

final probabilityProvider =
    StateNotifierProvider<ProbabilityNotifier, ProbabilityState>((ref) {
      return ProbabilityNotifier(ref.watch(apiServiceProvider));
    });

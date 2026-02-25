class PokerCard {
  final String suit;
  final String rank;

  PokerCard({required this.suit, required this.rank});

  String get code => '$suit$rank';

  factory PokerCard.fromCode(String code) {
    if (code.length != 2) {
      throw ArgumentError('Card code must be 2 characters');
    }
    return PokerCard(suit: code[0], rank: code[1]);
  }

  String get suitName {
    switch (suit.toUpperCase()) {
      case 'H':
        return 'Hearts';
      case 'S':
        return 'Spades';
      case 'C':
        return 'Clubs';
      case 'D':
        return 'Diamonds';
      default:
        return 'Unknown';
    }
  }

  String get suitSymbol {
    switch (suit.toUpperCase()) {
      case 'H':
        return '♥';
      case 'S':
        return '♠';
      case 'C':
        return '♣';
      case 'D':
        return '♦';
      default:
        return '?';
    }
  }

  String get rankName {
    switch (rank.toUpperCase()) {
      case 'A':
        return 'Ace';
      case 'K':
        return 'King';
      case 'Q':
        return 'Queen';
      case 'J':
        return 'Jack';
      case 'T':
        return '10';
      default:
        return rank;
    }
  }

  String get displayRank {
    return rank.toUpperCase() == 'T' ? '10' : rank.toUpperCase();
  }

  bool get isRed => suit.toUpperCase() == 'H' || suit.toUpperCase() == 'D';

  @override
  bool operator ==(Object other) {
    if (identical(this, other)) return true;
    return other is PokerCard && other.suit == suit && other.rank == rank;
  }

  @override
  int get hashCode => suit.hashCode ^ rank.hashCode;
}

class EvaluateResponse {
  final List<String> bestHand;
  final int category;
  final String categoryName;
  final int score;
  final List<int> kickers;
  final String description;

  EvaluateResponse({
    required this.bestHand,
    required this.category,
    required this.categoryName,
    required this.score,
    required this.kickers,
    required this.description,
  });

  factory EvaluateResponse.fromJson(Map<String, dynamic> json) {
    return EvaluateResponse(
      bestHand: List<String>.from(json['best_hand'] ?? []),
      category: json['category'] ?? 0,
      categoryName: json['category_name'] ?? '',
      score: json['score'] ?? 0,
      kickers: List<int>.from(json['kickers'] ?? []),
      description: json['description'] ?? '',
    );
  }
}

class PlayerHandResult {
  final List<String> bestHand;
  final int category;
  final String categoryName;
  final int score;
  final String description;

  PlayerHandResult({
    required this.bestHand,
    required this.category,
    required this.categoryName,
    required this.score,
    required this.description,
  });

  factory PlayerHandResult.fromJson(Map<String, dynamic> json) {
    return PlayerHandResult(
      bestHand: List<String>.from(json['best_hand'] ?? []),
      category: json['category'] ?? 0,
      categoryName: json['category_name'] ?? '',
      score: json['score'] ?? 0,
      description: json['description'] ?? '',
    );
  }
}

class CompareResponse {
  final PlayerHandResult player1;
  final PlayerHandResult player2;
  final String winner;
  final String explanation;

  CompareResponse({
    required this.player1,
    required this.player2,
    required this.winner,
    required this.explanation,
  });

  factory CompareResponse.fromJson(Map<String, dynamic> json) {
    return CompareResponse(
      player1: PlayerHandResult.fromJson(json['player1'] ?? {}),
      player2: PlayerHandResult.fromJson(json['player2'] ?? {}),
      winner: json['winner'] ?? '',
      explanation: json['explanation'] ?? '',
    );
  }
}

class ProbabilityResponse {
  final double winPercent;
  final double tiePercent;
  final double losePercent;
  final int simulationsRun;
  final int numPlayers;
  final int communityCardsKnown;

  ProbabilityResponse({
    required this.winPercent,
    required this.tiePercent,
    required this.losePercent,
    required this.simulationsRun,
    required this.numPlayers,
    required this.communityCardsKnown,
  });

  factory ProbabilityResponse.fromJson(Map<String, dynamic> json) {
    return ProbabilityResponse(
      winPercent: (json['win_percent'] ?? 0).toDouble(),
      tiePercent: (json['tie_percent'] ?? 0).toDouble(),
      losePercent: (json['lose_percent'] ?? 0).toDouble(),
      simulationsRun: json['simulations_run'] ?? 0,
      numPlayers: json['num_players'] ?? 0,
      communityCardsKnown: json['community_cards_known'] ?? 0,
    );
  }
}

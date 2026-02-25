import 'dart:convert';
import 'package:http/http.dart' as http;
import '../models/models.dart';

class ApiService {
  final String baseUrl;

  ApiService({required this.baseUrl});

  Future<EvaluateResponse> evaluate({
    required List<String> playerCards,
    required List<String> communityCards,
  }) async {
    final response = await http.post(
      Uri.parse('$baseUrl/api/v1/evaluate'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({
        'player_cards': playerCards,
        'community_cards': communityCards,
      }),
    );

    if (response.statusCode == 200) {
      return EvaluateResponse.fromJson(jsonDecode(response.body));
    } else {
      final error = jsonDecode(response.body);
      throw ApiException(
        message: error['error'] ?? 'Unknown error',
        details: error['details'] ?? '',
      );
    }
  }

  Future<CompareResponse> compare({
    required List<String> player1Cards,
    required List<String> player2Cards,
    required List<String> communityCards,
  }) async {
    final response = await http.post(
      Uri.parse('$baseUrl/api/v1/compare'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({
        'player1_cards': player1Cards,
        'player2_cards': player2Cards,
        'community_cards': communityCards,
      }),
    );

    if (response.statusCode == 200) {
      return CompareResponse.fromJson(jsonDecode(response.body));
    } else {
      final error = jsonDecode(response.body);
      throw ApiException(
        message: error['error'] ?? 'Unknown error',
        details: error['details'] ?? '',
      );
    }
  }

  Future<ProbabilityResponse> probability({
    required List<String> playerCards,
    required List<String> communityCards,
    required int numPlayers,
    required int numSimulations,
  }) async {
    final response = await http.post(
      Uri.parse('$baseUrl/api/v1/probability'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({
        'player_cards': playerCards,
        'community_cards': communityCards,
        'num_players': numPlayers,
        'num_simulations': numSimulations,
      }),
    );

    if (response.statusCode == 200) {
      return ProbabilityResponse.fromJson(jsonDecode(response.body));
    } else {
      final error = jsonDecode(response.body);
      throw ApiException(
        message: error['error'] ?? 'Unknown error',
        details: error['details'] ?? '',
      );
    }
  }

  Future<bool> healthCheck() async {
    try {
      final response = await http.get(Uri.parse('$baseUrl/api/v1/health'));
      return response.statusCode == 200;
    } catch (e) {
      return false;
    }
  }
}

class ApiException implements Exception {
  final String message;
  final String details;

  ApiException({required this.message, this.details = ''});

  @override
  String toString() {
    if (details.isNotEmpty) {
      return '$message: $details';
    }
    return message;
  }
}

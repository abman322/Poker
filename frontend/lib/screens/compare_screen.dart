import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../providers/poker_providers.dart';
import '../widgets/card_widgets.dart';
import '../theme/app_theme.dart';
import '../models/models.dart';

class CompareScreen extends ConsumerStatefulWidget {
  const CompareScreen({super.key});

  @override
  ConsumerState<CompareScreen> createState() => _CompareScreenState();
}

class _CompareScreenState extends ConsumerState<CompareScreen> {
  int _selectedPlayer = 1; // 1 = Player 1, 2 = Player 2, 0 = Community

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(compareProvider);
    final notifier = ref.read(compareProvider.notifier);

    final allUsedCards = [
      ...state.player1Cards,
      ...state.player2Cards,
      ...state.communityCards,
    ];

    return Scaffold(
      appBar: AppBar(
        title: const Text('Compare Hands'),
        actions: [
          IconButton(
            icon: const Icon(Icons.refresh),
            onPressed: () => notifier.reset(),
            tooltip: 'Reset',
          ),
        ],
      ),
      body: LoadingOverlay(
        isLoading: state.isLoading,
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(16),
          child: Center(
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 900),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  // Instructions
                  Card(
                    child: const Padding(
                      padding: EdgeInsets.all(16),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Row(
                            children: [
                              Icon(Icons.info_outline, color: AppTheme.gold),
                              SizedBox(width: 8),
                              Text(
                                'Hand Comparison',
                                style: TextStyle(
                                  fontSize: 18,
                                  fontWeight: FontWeight.bold,
                                ),
                              ),
                            ],
                          ),
                          SizedBox(height: 8),
                          Text(
                            'Enter cards for both players and the community cards to determine the winner.',
                            style: TextStyle(color: Colors.white70),
                          ),
                        ],
                      ),
                    ),
                  ),
                  const SizedBox(height: 16),

                  // Error message
                  if (state.error != null) ...[
                    ErrorMessage(message: state.error!),
                    const SizedBox(height: 16),
                  ],

                  // Player selection tabs
                  Card(
                    child: Padding(
                      padding: const EdgeInsets.all(8),
                      child: Row(
                        children: [
                          Expanded(
                            child: _buildTabButton(
                              'Player 1',
                              1,
                              state.player1Cards.length,
                              2,
                            ),
                          ),
                          const SizedBox(width: 8),
                          Expanded(
                            child: _buildTabButton(
                              'Player 2',
                              2,
                              state.player2Cards.length,
                              2,
                            ),
                          ),
                          const SizedBox(width: 8),
                          Expanded(
                            child: _buildTabButton(
                              'Community',
                              0,
                              state.communityCards.length,
                              5,
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                  const SizedBox(height: 16),

                  // Cards display
                  Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Expanded(
                        child: Card(
                          shape: RoundedRectangleBorder(
                            borderRadius: BorderRadius.circular(12),
                            side: _selectedPlayer == 1
                                ? const BorderSide(
                                    color: AppTheme.gold,
                                    width: 2,
                                  )
                                : BorderSide.none,
                          ),
                          child: InkWell(
                            onTap: () => setState(() => _selectedPlayer = 1),
                            borderRadius: BorderRadius.circular(12),
                            child: Padding(
                              padding: const EdgeInsets.all(12),
                              child: CardRow(
                                title: 'Player 1',
                                cards: state.player1Cards,
                                maxCards: 2,
                                onRemove: (i) => notifier.removePlayer1Card(i),
                              ),
                            ),
                          ),
                        ),
                      ),
                      const SizedBox(width: 12),
                      Expanded(
                        child: Card(
                          shape: RoundedRectangleBorder(
                            borderRadius: BorderRadius.circular(12),
                            side: _selectedPlayer == 2
                                ? const BorderSide(
                                    color: AppTheme.gold,
                                    width: 2,
                                  )
                                : BorderSide.none,
                          ),
                          child: InkWell(
                            onTap: () => setState(() => _selectedPlayer = 2),
                            borderRadius: BorderRadius.circular(12),
                            child: Padding(
                              padding: const EdgeInsets.all(12),
                              child: CardRow(
                                title: 'Player 2',
                                cards: state.player2Cards,
                                maxCards: 2,
                                onRemove: (i) => notifier.removePlayer2Card(i),
                              ),
                            ),
                          ),
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 12),

                  // Community cards
                  Card(
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(12),
                      side: _selectedPlayer == 0
                          ? const BorderSide(color: AppTheme.gold, width: 2)
                          : BorderSide.none,
                    ),
                    child: InkWell(
                      onTap: () => setState(() => _selectedPlayer = 0),
                      borderRadius: BorderRadius.circular(12),
                      child: Padding(
                        padding: const EdgeInsets.all(12),
                        child: CardRow(
                          title: 'Community Cards',
                          cards: state.communityCards,
                          maxCards: 5,
                          onRemove: (i) => notifier.removeCommunityCard(i),
                        ),
                      ),
                    ),
                  ),
                  const SizedBox(height: 16),

                  // Card selector
                  CardSelector(
                    usedCards: allUsedCards,
                    onCardSelected: (card) {
                      if (_selectedPlayer == 1 &&
                          state.player1Cards.length < 2) {
                        notifier.addPlayer1Card(card);
                      } else if (_selectedPlayer == 2 &&
                          state.player2Cards.length < 2) {
                        notifier.addPlayer2Card(card);
                      } else if (_selectedPlayer == 0 &&
                          state.communityCards.length < 5) {
                        notifier.addCommunityCard(card);
                      }
                    },
                  ),
                  const SizedBox(height: 24),

                  // Compare Button
                  ElevatedButton.icon(
                    onPressed: state.player1Cards.length == 2 &&
                            state.player2Cards.length == 2 &&
                            state.communityCards.length == 5
                        ? () => notifier.compare()
                        : null,
                    icon: const Icon(Icons.compare_arrows),
                    label: const Text('Compare Hands'),
                    style: ElevatedButton.styleFrom(
                      padding: const EdgeInsets.symmetric(vertical: 16),
                      textStyle: const TextStyle(fontSize: 18),
                    ),
                  ),
                  const SizedBox(height: 24),

                  // Results
                  if (state.result != null) _buildResultCard(state.result!),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }

  Widget _buildTabButton(String label, int value, int current, int max) {
    final isSelected = _selectedPlayer == value;
    final isComplete = current == max;

    return ElevatedButton(
      onPressed: () => setState(() => _selectedPlayer = value),
      style: ElevatedButton.styleFrom(
        backgroundColor: isSelected ? AppTheme.gold : AppTheme.darkGreen,
        foregroundColor: isSelected ? Colors.black : Colors.white,
        padding: const EdgeInsets.symmetric(vertical: 12),
      ),
      child: Row(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Text(label),
          const SizedBox(width: 4),
          Icon(
            isComplete ? Icons.check_circle : Icons.circle_outlined,
            size: 16,
            color: isComplete ? Colors.green : Colors.grey,
          ),
        ],
      ),
    );
  }

  Widget _buildResultCard(CompareResponse result) {
    Color getWinnerColor(String player) {
      if (result.winner == 'tie') return AppTheme.gold;
      if (result.winner == player) return Colors.green;
      return Colors.red;
    }

    return Column(
      children: [
        // Winner announcement
        Container(
          padding: const EdgeInsets.all(16),
          decoration: BoxDecoration(
            color: result.winner == 'tie'
                ? AppTheme.gold.withValues(alpha: 0.2)
                : Colors.green.withValues(alpha: 0.2),
            borderRadius: BorderRadius.circular(12),
            border: Border.all(
              color: result.winner == 'tie' ? AppTheme.gold : Colors.green,
              width: 2,
            ),
          ),
          child: Column(
            children: [
              Icon(
                result.winner == 'tie' ? Icons.handshake : Icons.emoji_events,
                size: 48,
                color: result.winner == 'tie' ? AppTheme.gold : Colors.green,
              ),
              const SizedBox(height: 8),
              Text(
                result.winner == 'tie'
                    ? 'It\'s a Tie!'
                    : '${result.winner == 'player1' ? 'Player 1' : 'Player 2'} Wins!',
                style: const TextStyle(
                  fontSize: 24,
                  fontWeight: FontWeight.bold,
                ),
              ),
              const SizedBox(height: 8),
              Text(
                result.explanation,
                textAlign: TextAlign.center,
                style: const TextStyle(color: Colors.white70),
              ),
            ],
          ),
        ),
        const SizedBox(height: 16),

        // Player results
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(
              child: _buildPlayerResult(
                'Player 1',
                result.player1,
                getWinnerColor('player1'),
              ),
            ),
            const SizedBox(width: 16),
            Expanded(
              child: _buildPlayerResult(
                'Player 2',
                result.player2,
                getWinnerColor('player2'),
              ),
            ),
          ],
        ),
      ],
    );
  }

  Widget _buildPlayerResult(
    String title,
    PlayerHandResult result,
    Color borderColor,
  ) {
    return ResultCard(
      title: title,
      borderColor: borderColor,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
            decoration: BoxDecoration(
              color: AppTheme.primaryGreen,
              borderRadius: BorderRadius.circular(6),
            ),
            child: Text(
              result.categoryName,
              style: const TextStyle(
                fontWeight: FontWeight.bold,
                color: Colors.white,
              ),
            ),
          ),
          const SizedBox(height: 12),
          Text(
            result.description,
            style: const TextStyle(fontSize: 12, color: Colors.white70),
          ),
          const SizedBox(height: 12),
          Wrap(
            spacing: 4,
            runSpacing: 4,
            children: result.bestHand.map((cardCode) {
              return PlayingCardWidget(
                card: PokerCard.fromCode(cardCode),
                showRemove: false,
                width: 45,
                height: 63,
              );
            }).toList(),
          ),
        ],
      ),
    );
  }
}

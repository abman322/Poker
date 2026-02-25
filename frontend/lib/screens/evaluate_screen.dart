import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../providers/poker_providers.dart';
import '../widgets/card_widgets.dart';
import '../theme/app_theme.dart';
import '../models/models.dart';

class EvaluateScreen extends ConsumerWidget {
  const EvaluateScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch(evaluateProvider);
    final notifier = ref.read(evaluateProvider.notifier);

    final allUsedCards = [...state.playerCards, ...state.communityCards];

    return Scaffold(
      appBar: AppBar(
        title: const Text('Evaluate Hand'),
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
              constraints: const BoxConstraints(maxWidth: 800),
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
                                'Hand Evaluation',
                                style: TextStyle(
                                  fontSize: 18,
                                  fontWeight: FontWeight.bold,
                                ),
                              ),
                            ],
                          ),
                          SizedBox(height: 8),
                          Text(
                            'Select your 2 hole cards and 5 community cards to evaluate your best hand.',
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

                  // Player Cards
                  Card(
                    child: Padding(
                      padding: const EdgeInsets.all(16),
                      child: CardRow(
                        title: 'Your Hole Cards',
                        cards: state.playerCards,
                        maxCards: 2,
                        onRemove: (index) => notifier.removePlayerCard(index),
                      ),
                    ),
                  ),
                  const SizedBox(height: 16),

                  // Community Cards
                  Card(
                    child: Padding(
                      padding: const EdgeInsets.all(16),
                      child: CardRow(
                        title: 'Community Cards (Board)',
                        cards: state.communityCards,
                        maxCards: 5,
                        onRemove: (index) =>
                            notifier.removeCommunityCard(index),
                      ),
                    ),
                  ),
                  const SizedBox(height: 16),

                  // Card Selector
                  CardSelector(
                    usedCards: allUsedCards,
                    onCardSelected: (card) {
                      if (state.playerCards.length < 2) {
                        notifier.addPlayerCard(card);
                      } else if (state.communityCards.length < 5) {
                        notifier.addCommunityCard(card);
                      }
                    },
                  ),
                  const SizedBox(height: 24),

                  // Evaluate Button
                  ElevatedButton.icon(
                    onPressed: state.playerCards.length == 2 &&
                            state.communityCards.length == 5
                        ? () => notifier.evaluate()
                        : null,
                    icon: const Icon(Icons.calculate),
                    label: const Text('Evaluate Hand'),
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

  Widget _buildResultCard(EvaluateResponse result) {
    return ResultCard(
      title: 'Result',
      borderColor: AppTheme.gold,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          // Hand Category
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
            decoration: BoxDecoration(
              color: AppTheme.primaryGreen,
              borderRadius: BorderRadius.circular(8),
            ),
            child: Text(
              result.categoryName,
              style: const TextStyle(
                fontSize: 24,
                fontWeight: FontWeight.bold,
                color: Colors.white,
              ),
            ),
          ),
          const SizedBox(height: 16),

          // Description
          Text(
            result.description,
            style: const TextStyle(fontSize: 16, color: Colors.white70),
          ),
          const SizedBox(height: 16),

          // Best Hand
          const Text(
            'Best 5 Cards:',
            style: TextStyle(
              fontSize: 14,
              fontWeight: FontWeight.w500,
              color: Colors.white70,
            ),
          ),
          const SizedBox(height: 8),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: result.bestHand.map((cardCode) {
              return PlayingCardWidget(
                card: PokerCard.fromCode(cardCode),
                showRemove: false,
              );
            }).toList(),
          ),
          const SizedBox(height: 16),

          // Score
          Row(
            children: [
              const Text('Score: ', style: TextStyle(color: Colors.white70)),
              Text(
                '${result.score}',
                style: const TextStyle(
                  color: AppTheme.gold,
                  fontWeight: FontWeight.bold,
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../providers/poker_providers.dart';
import '../widgets/card_widgets.dart';
import '../theme/app_theme.dart';
import '../models/models.dart';

class ProbabilityScreen extends ConsumerStatefulWidget {
  const ProbabilityScreen({super.key});

  @override
  ConsumerState<ProbabilityScreen> createState() => _ProbabilityScreenState();
}

class _ProbabilityScreenState extends ConsumerState<ProbabilityScreen> {
  bool _selectingCommunity = false;

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(probabilityProvider);
    final notifier = ref.read(probabilityProvider.notifier);

    final allUsedCards = [...state.playerCards, ...state.communityCards];

    return Scaffold(
      appBar: AppBar(
        title: const Text('Win Probability'),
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
                                'Monte Carlo Simulation',
                                style: TextStyle(
                                  fontSize: 18,
                                  fontWeight: FontWeight.bold,
                                ),
                              ),
                            ],
                          ),
                          SizedBox(height: 8),
                          Text(
                            'Enter your hole cards and optionally some community cards to calculate your win probability against random opponents.',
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
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(12),
                      side:
                          !_selectingCommunity
                              ? const BorderSide(color: AppTheme.gold, width: 2)
                              : BorderSide.none,
                    ),
                    child: InkWell(
                      onTap: () => setState(() => _selectingCommunity = false),
                      borderRadius: BorderRadius.circular(12),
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
                  ),
                  const SizedBox(height: 16),

                  // Community Cards (optional)
                  Card(
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(12),
                      side:
                          _selectingCommunity
                              ? const BorderSide(color: AppTheme.gold, width: 2)
                              : BorderSide.none,
                    ),
                    child: InkWell(
                      onTap: () => setState(() => _selectingCommunity = true),
                      borderRadius: BorderRadius.circular(12),
                      child: Padding(
                        padding: const EdgeInsets.all(16),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Row(
                              children: [
                                Expanded(
                                  child: Text(
                                    'Community Cards (Optional) ${state.communityCards.isEmpty ? '' : '(${state.communityCards.length}/5)'}',
                                    style: const TextStyle(
                                      fontSize: 14,
                                      fontWeight: FontWeight.w500,
                                      color: Colors.white70,
                                    ),
                                  ),
                                ),
                                if (state.communityCards.isNotEmpty)
                                  TextButton(
                                    onPressed: () {
                                      for (
                                        var i = state.communityCards.length - 1;
                                        i >= 0;
                                        i--
                                      ) {
                                        notifier.removeCommunityCard(i);
                                      }
                                    },
                                    child: const Text('Clear'),
                                  ),
                              ],
                            ),
                            const SizedBox(height: 8),
                            Wrap(
                              spacing: 8,
                              runSpacing: 8,
                              children: [
                                for (
                                  var i = 0;
                                  i < state.communityCards.length;
                                  i++
                                )
                                  PlayingCardWidget(
                                    card: state.communityCards[i],
                                    onRemove:
                                        () => notifier.removeCommunityCard(i),
                                  ),
                                if (state.communityCards.isEmpty)
                                  const Text(
                                    'Tap to add community cards (Flop, Turn, River)',
                                    style: TextStyle(
                                      color: Colors.white38,
                                      fontStyle: FontStyle.italic,
                                    ),
                                  ),
                              ],
                            ),
                          ],
                        ),
                      ),
                    ),
                  ),
                  const SizedBox(height: 16),

                  // Settings
                  Card(
                    child: Padding(
                      padding: const EdgeInsets.all(16),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          const Text(
                            'Simulation Settings',
                            style: TextStyle(
                              fontSize: 16,
                              fontWeight: FontWeight.bold,
                            ),
                          ),
                          const SizedBox(height: 16),
                          Row(
                            children: [
                              Expanded(
                                child: Column(
                                  crossAxisAlignment: CrossAxisAlignment.start,
                                  children: [
                                    const Text(
                                      'Number of Players',
                                      style: TextStyle(color: Colors.white70),
                                    ),
                                    const SizedBox(height: 8),
                                    DropdownButtonFormField<int>(
                                      value: state.numPlayers,
                                      decoration: const InputDecoration(
                                        contentPadding: EdgeInsets.symmetric(
                                          horizontal: 12,
                                          vertical: 8,
                                        ),
                                      ),
                                      items:
                                          [2, 3, 4, 5, 6, 7, 8, 9, 10]
                                              .map(
                                                (n) => DropdownMenuItem(
                                                  value: n,
                                                  child: Text('$n players'),
                                                ),
                                              )
                                              .toList(),
                                      onChanged: (value) {
                                        if (value != null) {
                                          notifier.setNumPlayers(value);
                                        }
                                      },
                                    ),
                                  ],
                                ),
                              ),
                              const SizedBox(width: 16),
                              Expanded(
                                child: Column(
                                  crossAxisAlignment: CrossAxisAlignment.start,
                                  children: [
                                    const Text(
                                      'Simulations',
                                      style: TextStyle(color: Colors.white70),
                                    ),
                                    const SizedBox(height: 8),
                                    DropdownButtonFormField<int>(
                                      value: state.numSimulations,
                                      decoration: const InputDecoration(
                                        contentPadding: EdgeInsets.symmetric(
                                          horizontal: 12,
                                          vertical: 8,
                                        ),
                                      ),
                                      items:
                                          [1000, 5000, 10000, 50000, 100000]
                                              .map(
                                                (n) => DropdownMenuItem(
                                                  value: n,
                                                  child: Text(_formatNumber(n)),
                                                ),
                                              )
                                              .toList(),
                                      onChanged: (value) {
                                        if (value != null) {
                                          notifier.setNumSimulations(value);
                                        }
                                      },
                                    ),
                                  ],
                                ),
                              ),
                            ],
                          ),
                        ],
                      ),
                    ),
                  ),
                  const SizedBox(height: 16),

                  // Card selector
                  CardSelector(
                    usedCards: allUsedCards,
                    onCardSelected: (card) {
                      if (!_selectingCommunity &&
                          state.playerCards.length < 2) {
                        notifier.addPlayerCard(card);
                      } else if (_selectingCommunity &&
                          state.communityCards.length < 5) {
                        notifier.addCommunityCard(card);
                      } else if (state.playerCards.length < 2) {
                        notifier.addPlayerCard(card);
                      } else if (state.communityCards.length < 5) {
                        notifier.addCommunityCard(card);
                      }
                    },
                  ),
                  const SizedBox(height: 24),

                  // Calculate Button
                  ElevatedButton.icon(
                    onPressed:
                        state.playerCards.length == 2
                            ? () => notifier.calculate()
                            : null,
                    icon: const Icon(Icons.calculate),
                    label: const Text('Calculate Probability'),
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

  String _formatNumber(int n) {
    if (n >= 1000) {
      return '${(n / 1000).toStringAsFixed(0)}K';
    }
    return n.toString();
  }

  Widget _buildResultCard(ProbabilityResponse result) {
    return ResultCard(
      title: 'Probability Results',
      borderColor: AppTheme.gold,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          // Win/Tie/Lose bars
          _buildProgressBar('Win', result.winPercent, Colors.green),
          const SizedBox(height: 12),
          _buildProgressBar('Tie', result.tiePercent, AppTheme.gold),
          const SizedBox(height: 12),
          _buildProgressBar('Lose', result.losePercent, Colors.red),
          const SizedBox(height: 24),

          // Statistics
          Wrap(
            spacing: 16,
            runSpacing: 8,
            children: [
              _buildStatChip(
                icon: Icons.people,
                label: 'Players',
                value: '${result.numPlayers}',
              ),
              _buildStatChip(
                icon: Icons.loop,
                label: 'Simulations',
                value: _formatNumber(result.simulationsRun),
              ),
              _buildStatChip(
                icon: Icons.style,
                label: 'Community',
                value: '${result.communityCardsKnown}/5',
              ),
            ],
          ),
        ],
      ),
    );
  }

  Widget _buildProgressBar(String label, double percent, Color color) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            Text(
              label,
              style: const TextStyle(
                fontWeight: FontWeight.w500,
                color: Colors.white,
              ),
            ),
            Text(
              '${percent.toStringAsFixed(1)}%',
              style: TextStyle(
                fontWeight: FontWeight.bold,
                color: color,
                fontSize: 18,
              ),
            ),
          ],
        ),
        const SizedBox(height: 4),
        ClipRRect(
          borderRadius: BorderRadius.circular(4),
          child: LinearProgressIndicator(
            value: percent / 100,
            backgroundColor: Colors.grey.withValues(alpha: 0.3),
            valueColor: AlwaysStoppedAnimation<Color>(color),
            minHeight: 12,
          ),
        ),
      ],
    );
  }

  Widget _buildStatChip({
    required IconData icon,
    required String label,
    required String value,
  }) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      decoration: BoxDecoration(
        color: AppTheme.darkGreen.withValues(alpha: 0.5),
        borderRadius: BorderRadius.circular(8),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(icon, size: 16, color: Colors.white70),
          const SizedBox(width: 6),
          Text(
            '$label: ',
            style: const TextStyle(color: Colors.white70, fontSize: 12),
          ),
          Text(
            value,
            style: const TextStyle(
              fontWeight: FontWeight.bold,
              color: Colors.white,
            ),
          ),
        ],
      ),
    );
  }
}

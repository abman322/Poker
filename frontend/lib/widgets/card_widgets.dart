import 'package:flutter/material.dart';
import '../models/models.dart';
import '../theme/app_theme.dart';

class PlayingCardWidget extends StatelessWidget {
  final PokerCard card;
  final VoidCallback? onRemove;
  final bool showRemove;
  final double width;
  final double height;

  const PlayingCardWidget({
    super.key,
    required this.card,
    this.onRemove,
    this.showRemove = true,
    this.width = 60,
    this.height = 84,
  });

  @override
  Widget build(BuildContext context) {
    final isRed = card.isRed;
    final color = isRed ? SuitColors.hearts : SuitColors.spades;

    return Stack(
      clipBehavior: Clip.none,
      children: [
        Container(
          width: width,
          height: height,
          decoration: BoxDecoration(
            color: Colors.white,
            borderRadius: BorderRadius.circular(8),
            boxShadow: [
              BoxShadow(
                color: Colors.black.withValues(alpha: 0.3),
                blurRadius: 4,
                offset: const Offset(2, 2),
              ),
            ],
          ),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Text(
                card.displayRank,
                style: TextStyle(
                  fontSize: 20,
                  fontWeight: FontWeight.bold,
                  color: color,
                ),
              ),
              Text(
                card.suitSymbol,
                style: TextStyle(fontSize: 24, color: color),
              ),
            ],
          ),
        ),
        if (showRemove && onRemove != null)
          Positioned(
            top: -8,
            right: -8,
            child: GestureDetector(
              onTap: onRemove,
              child: Container(
                width: 20,
                height: 20,
                decoration: const BoxDecoration(
                  color: Colors.red,
                  shape: BoxShape.circle,
                ),
                child: const Icon(Icons.close, size: 14, color: Colors.white),
              ),
            ),
          ),
      ],
    );
  }
}

class EmptyCardSlot extends StatelessWidget {
  final double width;
  final double height;
  final String? label;

  const EmptyCardSlot({
    super.key,
    this.width = 60,
    this.height = 84,
    this.label,
  });

  @override
  Widget build(BuildContext context) {
    return Container(
      width: width,
      height: height,
      decoration: BoxDecoration(
        color: Colors.grey.withValues(alpha: 0.2),
        borderRadius: BorderRadius.circular(8),
        border: Border.all(
          color: Colors.grey.withValues(alpha: 0.5),
          width: 2,
          style: BorderStyle.solid,
        ),
      ),
      child: Center(
        child: label != null
            ? Text(
                label!,
                style: TextStyle(
                  color: Colors.grey.withValues(alpha: 0.7),
                  fontSize: 12,
                ),
              )
            : Icon(Icons.add, color: Colors.grey.withValues(alpha: 0.7)),
      ),
    );
  }
}

class CardSelector extends StatelessWidget {
  final Function(PokerCard) onCardSelected;
  final List<PokerCard> usedCards;

  const CardSelector({
    super.key,
    required this.onCardSelected,
    this.usedCards = const [],
  });

  static const suits = ['H', 'S', 'C', 'D'];
  static const ranks = [
    'A',
    'K',
    'Q',
    'J',
    'T',
    '9',
    '8',
    '7',
    '6',
    '5',
    '4',
    '3',
    '2',
  ];

  bool _isUsed(String suit, String rank) {
    return usedCards.any((c) => c.suit == suit && c.rank == rank);
  }

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: AppTheme.feltGreen.withValues(alpha: 0.3),
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: AppTheme.gold.withValues(alpha: 0.3)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Text(
            'Select a PokerCard',
            style: TextStyle(
              fontSize: 16,
              fontWeight: FontWeight.bold,
              color: Colors.white,
            ),
          ),
          const SizedBox(height: 12),
          for (var suit in suits) ...[
            _buildSuitRow(suit),
            const SizedBox(height: 8),
          ],
        ],
      ),
    );
  }

  Widget _buildSuitRow(String suit) {
    final isRed = suit == 'H' || suit == 'D';
    final color = isRed ? SuitColors.hearts : SuitColors.spades;
    final suitSymbol = _getSuitSymbol(suit);

    return SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      child: Row(
        children: [
          Container(
            width: 30,
            alignment: Alignment.center,
            child: Text(
              suitSymbol,
              style: TextStyle(fontSize: 20, color: color),
            ),
          ),
          const SizedBox(width: 8),
          for (var rank in ranks)
            Padding(
              padding: const EdgeInsets.only(right: 4),
              child: _buildCardButton(suit, rank, color),
            ),
        ],
      ),
    );
  }

  Widget _buildCardButton(String suit, String rank, Color color) {
    final isUsed = _isUsed(suit, rank);
    final displayRank = rank == 'T' ? '10' : rank;

    return InkWell(
      onTap: isUsed
          ? null
          : () => onCardSelected(PokerCard(suit: suit, rank: rank)),
      child: Container(
        width: 36,
        height: 32,
        decoration: BoxDecoration(
          color: isUsed ? Colors.grey.withValues(alpha: 0.3) : Colors.white,
          borderRadius: BorderRadius.circular(4),
          border: Border.all(color: isUsed ? Colors.grey : color, width: 1),
        ),
        alignment: Alignment.center,
        child: Text(
          displayRank,
          style: TextStyle(
            fontSize: 14,
            fontWeight: FontWeight.bold,
            color: isUsed ? Colors.grey : color,
          ),
        ),
      ),
    );
  }

  String _getSuitSymbol(String suit) {
    switch (suit) {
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
}

class CardRow extends StatelessWidget {
  final String title;
  final List<PokerCard> cards;
  final int maxCards;
  final Function(int) onRemove;
  final bool showSlots;

  const CardRow({
    super.key,
    required this.title,
    required this.cards,
    required this.maxCards,
    required this.onRemove,
    this.showSlots = true,
  });

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          '$title (${cards.length}/$maxCards)',
          style: const TextStyle(
            fontSize: 14,
            fontWeight: FontWeight.w500,
            color: Colors.white70,
          ),
        ),
        const SizedBox(height: 8),
        Wrap(
          spacing: 8,
          runSpacing: 8,
          children: [
            for (var i = 0; i < cards.length; i++)
              PlayingCardWidget(card: cards[i], onRemove: () => onRemove(i)),
            if (showSlots)
              for (var i = cards.length; i < maxCards; i++)
                EmptyCardSlot(label: '${i + 1}'),
          ],
        ),
      ],
    );
  }
}

class ResultCard extends StatelessWidget {
  final String title;
  final Widget child;
  final Color? borderColor;

  const ResultCard({
    super.key,
    required this.title,
    required this.child,
    this.borderColor,
  });

  @override
  Widget build(BuildContext context) {
    return Card(
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(12),
        side: borderColor != null
            ? BorderSide(color: borderColor!, width: 2)
            : BorderSide.none,
      ),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              title,
              style: const TextStyle(
                fontSize: 18,
                fontWeight: FontWeight.bold,
                color: AppTheme.gold,
              ),
            ),
            const SizedBox(height: 12),
            child,
          ],
        ),
      ),
    );
  }
}

class LoadingOverlay extends StatelessWidget {
  final bool isLoading;
  final Widget child;

  const LoadingOverlay({
    super.key,
    required this.isLoading,
    required this.child,
  });

  @override
  Widget build(BuildContext context) {
    return Stack(
      children: [
        child,
        if (isLoading)
          Container(
            color: Colors.black.withValues(alpha: 0.5),
            child: const Center(
              child: CircularProgressIndicator(
                valueColor: AlwaysStoppedAnimation<Color>(AppTheme.gold),
              ),
            ),
          ),
      ],
    );
  }
}

class ErrorMessage extends StatelessWidget {
  final String message;
  final VoidCallback? onDismiss;

  const ErrorMessage({super.key, required this.message, this.onDismiss});

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: Colors.red.withValues(alpha: 0.2),
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: Colors.red),
      ),
      child: Row(
        children: [
          const Icon(Icons.error_outline, color: Colors.red),
          const SizedBox(width: 12),
          Expanded(
            child: Text(message, style: const TextStyle(color: Colors.red)),
          ),
          if (onDismiss != null)
            IconButton(
              icon: const Icon(Icons.close, color: Colors.red),
              onPressed: onDismiss,
            ),
        ],
      ),
    );
  }
}

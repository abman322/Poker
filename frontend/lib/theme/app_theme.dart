import 'package:flutter/material.dart';

class AppTheme {
  // Poker-themed colors
  static const Color primaryGreen = Color(0xFF1B5E20);
  static const Color darkGreen = Color(0xFF0D3B11);
  static const Color feltGreen = Color(0xFF2E7D32);
  static const Color gold = Color(0xFFFFD700);
  static const Color red = Color(0xFFD32F2F);
  static const Color black = Color(0xFF1A1A2E);
  static const Color cardWhite = Color(0xFFFAFAFA);

  static ThemeData get darkTheme {
    return ThemeData(
      brightness: Brightness.dark,
      primaryColor: primaryGreen,
      scaffoldBackgroundColor: black,
      colorScheme: const ColorScheme.dark(
        primary: primaryGreen,
        secondary: gold,
        surface: Color(0xFF252540),
        error: red,
      ),
      appBarTheme: const AppBarTheme(
        backgroundColor: darkGreen,
        foregroundColor: Colors.white,
        elevation: 0,
        centerTitle: true,
      ),
      cardTheme: CardTheme(
        color: const Color(0xFF252540),
        elevation: 4,
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
      ),
      elevatedButtonTheme: ElevatedButtonThemeData(
        style: ElevatedButton.styleFrom(
          backgroundColor: primaryGreen,
          foregroundColor: Colors.white,
          padding: const EdgeInsets.symmetric(horizontal: 24, vertical: 12),
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)),
        ),
      ),
      inputDecorationTheme: InputDecorationTheme(
        filled: true,
        fillColor: const Color(0xFF1A1A2E),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(8),
          borderSide: const BorderSide(color: Colors.grey),
        ),
        enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(8),
          borderSide: const BorderSide(color: Colors.grey),
        ),
        focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(8),
          borderSide: const BorderSide(color: gold, width: 2),
        ),
      ),
      dropdownMenuTheme: DropdownMenuThemeData(
        inputDecorationTheme: InputDecorationTheme(
          filled: true,
          fillColor: const Color(0xFF252540),
          border: OutlineInputBorder(borderRadius: BorderRadius.circular(8)),
        ),
      ),
      navigationBarTheme: NavigationBarThemeData(
        backgroundColor: darkGreen,
        indicatorColor: gold.withValues(alpha: 0.3),
        iconTheme: WidgetStateProperty.resolveWith((states) {
          if (states.contains(WidgetState.selected)) {
            return const IconThemeData(color: gold);
          }
          return const IconThemeData(color: Colors.white70);
        }),
        labelTextStyle: WidgetStateProperty.resolveWith((states) {
          if (states.contains(WidgetState.selected)) {
            return const TextStyle(color: gold, fontWeight: FontWeight.bold);
          }
          return const TextStyle(color: Colors.white70);
        }),
      ),
    );
  }
}

// Card suit colors
class SuitColors {
  static const Color hearts = Color(0xFFE53935);
  static const Color diamonds = Color(0xFFE53935);
  static const Color clubs = Color(0xFF212121);
  static const Color spades = Color(0xFF212121);

  static Color getSuitColor(String suit) {
    switch (suit.toUpperCase()) {
      case 'H':
        return hearts;
      case 'D':
        return diamonds;
      case 'C':
        return clubs;
      case 'S':
        return spades;
      default:
        return Colors.grey;
    }
  }
}

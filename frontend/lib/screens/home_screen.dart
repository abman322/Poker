import 'package:flutter/material.dart';
import '../theme/app_theme.dart';
import 'evaluate_screen.dart';
import 'compare_screen.dart';
import 'probability_screen.dart';

class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key});

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  int _selectedIndex = 0;

  final List<Widget> _screens = const [
    EvaluateScreen(),
    CompareScreen(),
    ProbabilityScreen(),
  ];

  @override
  Widget build(BuildContext context) {
    final isWideScreen = MediaQuery.of(context).size.width > 800;

    return Scaffold(
      body: Row(
        children: [
          if (isWideScreen)
            NavigationRail(
              selectedIndex: _selectedIndex,
              onDestinationSelected: (index) {
                setState(() {
                  _selectedIndex = index;
                });
              },
              backgroundColor: AppTheme.darkGreen,
              indicatorColor: AppTheme.gold.withValues(alpha: 0.3),
              labelType: NavigationRailLabelType.all,
              leading: const Padding(
                padding: EdgeInsets.symmetric(vertical: 16),
                child: Column(
                  children: [
                    Icon(Icons.casino, size: 32, color: AppTheme.gold),
                    SizedBox(height: 8),
                    Text(
                      'Poker',
                      style: TextStyle(
                        color: AppTheme.gold,
                        fontWeight: FontWeight.bold,
                      ),
                    ),
                  ],
                ),
              ),
              destinations: const [
                NavigationRailDestination(
                  icon: Icon(Icons.style_outlined),
                  selectedIcon: Icon(Icons.style, color: AppTheme.gold),
                  label: Text('Evaluate'),
                ),
                NavigationRailDestination(
                  icon: Icon(Icons.compare_arrows_outlined),
                  selectedIcon: Icon(
                    Icons.compare_arrows,
                    color: AppTheme.gold,
                  ),
                  label: Text('Compare'),
                ),
                NavigationRailDestination(
                  icon: Icon(Icons.percent_outlined),
                  selectedIcon: Icon(Icons.percent, color: AppTheme.gold),
                  label: Text('Probability'),
                ),
              ],
            ),
          Expanded(child: _screens[_selectedIndex]),
        ],
      ),
      bottomNavigationBar: isWideScreen
          ? null
          : NavigationBar(
              selectedIndex: _selectedIndex,
              onDestinationSelected: (index) {
                setState(() {
                  _selectedIndex = index;
                });
              },
              destinations: const [
                NavigationDestination(
                  icon: Icon(Icons.style_outlined),
                  selectedIcon: Icon(Icons.style),
                  label: 'Evaluate',
                ),
                NavigationDestination(
                  icon: Icon(Icons.compare_arrows_outlined),
                  selectedIcon: Icon(Icons.compare_arrows),
                  label: 'Compare',
                ),
                NavigationDestination(
                  icon: Icon(Icons.percent_outlined),
                  selectedIcon: Icon(Icons.percent),
                  label: 'Probability',
                ),
              ],
            ),
    );
  }
}

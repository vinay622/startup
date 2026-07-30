import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'providers/auth_provider.dart';
import 'providers/event_provider.dart';
import 'providers/match_provider.dart';
import 'providers/notification_provider.dart';
import 'services/api_service.dart';
import 'screens/splash_screen.dart';
import 'screens/home_screen.dart';
import 'screens/auth_screen.dart';
import 'screens/profile_screen.dart';
import 'screens/create_event_screen.dart';
import 'screens/event_detail_screen.dart';
import 'screens/event_lobby_screen.dart';
import 'screens/give_get_screen.dart';
import 'screens/match_screen.dart';
import 'screens/exchange_screen.dart';
import 'screens/organizer_dashboard_screen.dart';
import 'screens/notifications_screen.dart';
import 'screens/connections_screen.dart';

void main() {
  runApp(const GiveAndGetApp());
}

class GiveAndGetApp extends StatelessWidget {
  const GiveAndGetApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MultiProvider(
      providers: [
        ChangeNotifierProvider(create: (_) => AuthProvider(ApiService())),
        ChangeNotifierProvider(create: (_) => EventProvider(ApiService())),
        ChangeNotifierProvider(create: (_) => MatchProvider(ApiService())),
        ChangeNotifierProvider(create: (_) => NotificationProvider(ApiService())),
      ],
      child: MaterialApp(
        title: 'Give & Get',
        debugShowCheckedModeBanner: false,
        theme: ThemeData(
          colorScheme: ColorScheme.fromSeed(
            seedColor: const Color(0xFF6C63FF),
            brightness: Brightness.light,
          ),
          useMaterial3: true,
          fontFamily: 'Roboto',
          appBarTheme: const AppBarTheme(
            centerTitle: true,
            elevation: 0,
          ),
          elevatedButtonTheme: ElevatedButtonThemeData(
            style: ElevatedButton.styleFrom(
              padding: const EdgeInsets.symmetric(horizontal: 32, vertical: 16),
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(12),
              ),
            ),
          ),
          cardTheme: CardThemeData(
            elevation: 2,
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(16),
            ),
          ),
        ),
        initialRoute: '/splash',
        onGenerateRoute: (settings) {
          final args = settings.arguments as Map<String, dynamic>?;
          switch (settings.name) {
            case '/splash':
              return MaterialPageRoute(builder: (_) => const SplashScreen());
            case '/auth':
              return MaterialPageRoute(builder: (_) => const AuthScreen());
            case '/home':
              return MaterialPageRoute(builder: (_) => const HomeScreen());
            case '/profile':
              return MaterialPageRoute(builder: (_) => const ProfileScreen());
            case '/create-event':
              return MaterialPageRoute(builder: (_) => const CreateEventScreen());
            case '/event-detail':
              return MaterialPageRoute(
                builder: (_) => EventDetailScreen(eventId: args?['event_id'] ?? ''),
              );
            case '/event-lobby':
              return MaterialPageRoute(
                builder: (_) => EventLobbyScreen(eventId: args?['event_id'] ?? ''),
              );
            case '/give-get':
              return MaterialPageRoute(
                builder: (_) => GiveGetScreen(eventId: args?['event_id'] ?? ''),
              );
            case '/matches':
              return MaterialPageRoute(
                builder: (_) => MatchScreen(eventId: args?['event_id'] ?? ''),
              );
            case '/exchange':
              return MaterialPageRoute(
                builder: (_) => ExchangeScreen(
                  matchId: args?['match_id'] ?? '',
                  eventId: args?['event_id'] ?? '',
                ),
              );
            case '/organizer-dashboard':
              return MaterialPageRoute(
                builder: (_) => OrganizerDashboardScreen(eventId: args?['event_id'] ?? ''),
              );
            case '/notifications':
              return MaterialPageRoute(builder: (_) => const NotificationsScreen());
            case '/connections':
              return MaterialPageRoute(builder: (_) => const ConnectionsScreen());
            default:
              return MaterialPageRoute(builder: (_) => const HomeScreen());
          }
        },
      ),
    );
  }
}

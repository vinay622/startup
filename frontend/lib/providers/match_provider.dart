import 'package:flutter/foundation.dart';
import '../services/api_service.dart';

class MatchProvider extends ChangeNotifier {
  final ApiService _api;
  List<Map<String, dynamic>> _matches = [];
  Map<String, dynamic>? _activeExchange;
  bool _isLoading = false;

  MatchProvider(this._api);

  List<Map<String, dynamic>> get matches => _matches;
  Map<String, dynamic>? get activeExchange => _activeExchange;
  bool get isLoading => _isLoading;

  Future<void> fetchMatches(String eventId) async {
    _isLoading = true;
    notifyListeners();
    try {
      final res = await _api.get('/events/$eventId/matches');
      _matches = List<Map<String, dynamic>>.from(res['matches'] ?? []);
    } catch (e) {
      // ignore
    } finally {
      _isLoading = false;
      notifyListeners();
    }
  }

  Future<bool> startMatching(String eventId) async {
    try {
      final res = await _api.post('/events/$eventId/matching/start', {});
      return res['matches'] > 0;
    } catch (e) {
      return false;
    }
  }

  Future<bool> respondToMatch(String matchId, String action) async {
    try {
      final res = await _api.post('/matches/$matchId/respond', {'action': action});
      if (res['exchange_started'] == true) {
        _activeExchange = {
          'exchange_id': res['exchange_id'],
          'match_id': matchId,
        };
        notifyListeners();
      }
      await _refreshMatches(matchId);
      return true;
    } catch (e) {
      return false;
    }
  }

  Future<Map<String, dynamic>?> startExchange(String matchId, String eventId) async {
    try {
      final res = await _api.post('/matches/$matchId/exchange/start', {});
      _activeExchange = {
        'exchange_id': res['exchange_id'],
        'match_id': matchId,
        'started_at': res['started_at'],
        'duration_minutes': res['duration_minutes'],
      };
      notifyListeners();
      return _activeExchange;
    } catch (e) {
      return null;
    }
  }

  Future<bool> endExchange(String exchangeId) async {
    try {
      await _api.post('/exchanges/$exchangeId/end', {});
      _activeExchange = null;
      notifyListeners();
      return true;
    } catch (e) {
      return false;
    }
  }

  Future<bool> submitFeedback(String exchangeId, Map<String, dynamic> feedback) async {
    try {
      await _api.post('/exchanges/$exchangeId/feedback', feedback);
      return true;
    } catch (e) {
      return false;
    }
  }

  Future<Map<String, dynamic>> shareContacts(String exchangeId, bool consent, String followUp) async {
    try {
      return await _api.post('/exchanges/$exchangeId/share-contacts', {
        'share_consent': consent,
        'follow_up_commitment': followUp,
      });
    } catch (e) {
      return {'message': 'failed', 'mutual_consent': false};
    }
  }

  Future<void> _refreshMatches(String matchId) async {
    final idx = _matches.indexWhere((m) => m['id'] == matchId);
    if (idx != -1) {
      _matches[idx]['status'] = 'responded';
      notifyListeners();
    }
  }
}

import 'package:flutter/foundation.dart';
import '../services/api_service.dart';

class EventProvider extends ChangeNotifier {
  final ApiService _api;
  List<Map<String, dynamic>> _events = [];
  Map<String, dynamic>? _currentEvent;
  List<Map<String, dynamic>> _participants = [];
  bool _isLoading = false;

  EventProvider(this._api);

  List<Map<String, dynamic>> get events => _events;
  Map<String, dynamic>? get currentEvent => _currentEvent;
  List<Map<String, dynamic>> get participants => _participants;
  bool get isLoading => _isLoading;

  Future<void> fetchEvents() async {
    _isLoading = true;
    notifyListeners();
    try {
      final res = await _api.get('/events');
      _events = List<Map<String, dynamic>>.from(res['events'] ?? []);
    } catch (e) {
      // ignore
    } finally {
      _isLoading = false;
      notifyListeners();
    }
  }

  Future<Map<String, dynamic>?> fetchEvent(String eventId) async {
    try {
      final res = await _api.get('/events/$eventId');
      _currentEvent = res['event'] as Map<String, dynamic>;
      notifyListeners();
      return _currentEvent;
    } catch (e) {
      return null;
    }
  }

  Future<bool> createEvent(Map<String, dynamic> data) async {
    try {
      final res = await _api.post('/events', data);
      _events.insert(0, res['event'] as Map<String, dynamic>);
      notifyListeners();
      return true;
    } catch (e) {
      return false;
    }
  }

  Future<bool> updateEvent(String eventId, Map<String, dynamic> data) async {
    try {
      await _api.put('/events/$eventId', data);
      return true;
    } catch (e) {
      return false;
    }
  }

  Future<bool> updateEventStatus(String eventId, String status) async {
    try {
      await _api.patch('/events/$eventId/status', {'status': status});
      if (_currentEvent?['id'] == eventId) {
        _currentEvent?['status'] = status;
        notifyListeners();
      }
      return true;
    } catch (e) {
      return false;
    }
  }

  Future<bool> joinEvent({String? eventId, String? joinCode}) async {
    try {
      final body = <String, dynamic>{};
      if (eventId != null) body['event_id'] = eventId;
      if (joinCode != null) body['join_code'] = joinCode;
      await _api.post('/events/join', body);
      await fetchEvents();
      return true;
    } catch (e) {
      return false;
    }
  }

  Future<bool> leaveEvent(String eventId) async {
    try {
      await _api.post('/events/$eventId/leave', {});
      await fetchEvents();
      return true;
    } catch (e) {
      return false;
    }
  }

  Future<void> fetchParticipants(String eventId) async {
    try {
      final res = await _api.get('/events/$eventId/participants');
      _participants = List<Map<String, dynamic>>.from(res['participants'] ?? []);
      notifyListeners();
    } catch (e) {
      // ignore
    }
  }

  Future<bool> approveParticipant(String eventId, String userId) async {
    try {
      await _api.post('/events/$eventId/approve/$userId', {});
      await fetchParticipants(eventId);
      return true;
    } catch (e) {
      return false;
    }
  }

  Future<Map<String, dynamic>?> getReadiness(String eventId) async {
    try {
      return await _api.get('/events/$eventId/readiness');
    } catch (e) {
      return null;
    }
  }
}

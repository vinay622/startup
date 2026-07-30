import 'package:flutter/foundation.dart';
import '../services/api_service.dart';

class NotificationProvider extends ChangeNotifier {
  final ApiService _api;
  List<Map<String, dynamic>> _notifications = [];
  int _unreadCount = 0;

  NotificationProvider(this._api);

  List<Map<String, dynamic>> get notifications => _notifications;
  int get unreadCount => _unreadCount;

  Future<void> fetchNotifications() async {
    try {
      final res = await _api.get('/notifications');
      _notifications = List<Map<String, dynamic>>.from(res['notifications'] ?? []);
      _unreadCount = _notifications.where((n) => n['is_read'] == false).length;
      notifyListeners();
    } catch (e) {
      // ignore
    }
  }

  Future<void> markAsRead(String id) async {
    try {
      await _api.post('/notifications/$id/read', {});
      await fetchNotifications();
    } catch (e) {
      // ignore
    }
  }

  Future<void> markAllRead() async {
    try {
      await _api.post('/notifications/read-all', {});
      _unreadCount = 0;
      for (var n in _notifications) {
        n['is_read'] = true;
      }
      notifyListeners();
    } catch (e) {
      // ignore
    }
  }
}

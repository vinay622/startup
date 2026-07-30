import 'package:flutter/foundation.dart';
import '../services/api_service.dart';

class AuthProvider extends ChangeNotifier {
  final ApiService _api;
  Map<String, dynamic>? _user;
  bool _isLoading = false;
  bool _isNewUser = false;

  AuthProvider(this._api);

  Map<String, dynamic>? get user => _user;
  bool get isLoading => _isLoading;
  bool get isAuthenticated => _api.isAuthenticated;
  bool get isOrganizer => _user?['is_organizer'] == true;
  bool get isNewUser => _isNewUser;
  String? get userId => _user?['id']?.toString();
  String? get userName => _user?['name'] ?? '';
  String? get userEmail => _user?['email'];

  Future<void> init() async {
    await _api.init();
    if (_api.isAuthenticated) {
      await fetchProfile();
    }
  }

  Future<bool> sendOTP(String email) async {
    _isLoading = true;
    notifyListeners();
    try {
      await _api.post('/auth/send-otp', {'email': email});
      return true;
    } catch (e) {
      return false;
    } finally {
      _isLoading = false;
      notifyListeners();
    }
  }

  Future<bool> verifyOTP(String email, String code) async {
    _isLoading = true;
    notifyListeners();
    try {
      final res = await _api.post('/auth/verify-otp', {'email': email, 'code': code});
      await _api.setToken(res['token']);
      _user = res['user'];
      _isNewUser = res['is_new'] == true;
      return true;
    } catch (e) {
      return false;
    } finally {
      _isLoading = false;
      notifyListeners();
    }
  }

  Future<bool> login(String email, String password) async {
    _isLoading = true;
    notifyListeners();
    try {
      final res = await _api.post('/auth/login', {'email': email, 'password': password});
      await _api.setToken(res['token']);
      _user = res['user'];
      return true;
    } catch (e) {
      return false;
    } finally {
      _isLoading = false;
      notifyListeners();
    }
  }

  Future<bool> register(String email, String password) async {
    _isLoading = true;
    notifyListeners();
    try {
      final res = await _api.post('/auth/register', {'email': email, 'password': password});
      await _api.setToken(res['token']);
      _user = res['user'];
      return true;
    } catch (e) {
      return false;
    } finally {
      _isLoading = false;
      notifyListeners();
    }
  }

  Future<void> fetchProfile() async {
    try {
      final res = await _api.get('/profile');
      _user = res['user'];
      notifyListeners();
    } catch (e) {
      // ignore
    }
  }

  Future<bool> updateProfile(Map<String, dynamic> data) async {
    try {
      await _api.put('/profile', data);
      _user?.addAll(data);
      notifyListeners();
      return true;
    } catch (e) {
      return false;
    }
  }

  Future<bool> becomeOrganizer() async {
    try {
      await _api.post('/profile/become-organizer', {});
      _user?['is_organizer'] = true;
      notifyListeners();
      return true;
    } catch (e) {
      return false;
    }
  }

  Future<void> logout() async {
    await _api.clearToken();
    _user = null;
    notifyListeners();
  }

  Future<bool> acceptPrivacy() async {
    try {
      await _api.post('/profile/accept-privacy', {});
      return true;
    } catch (e) {
      return false;
    }
  }
}

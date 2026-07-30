import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../providers/auth_provider.dart';

class AuthScreen extends StatefulWidget {
  const AuthScreen({super.key});

  @override
  State<AuthScreen> createState() => _AuthScreenState();
}

class _AuthScreenState extends State<AuthScreen> {
  final _emailController = TextEditingController();
  final _passwordController = TextEditingController();
  final _otpController = TextEditingController();
  bool _showOTP = false;
  bool _isLogin = true;
  bool _otpSent = false;

  @override
  void dispose() {
    _emailController.dispose();
    _passwordController.dispose();
    _otpController.dispose();
    super.dispose();
  }

  Future<void> _handleAuth() async {
    final auth = context.read<AuthProvider>();

    if (_showOTP && _otpSent) {
      final success = await auth.verifyOTP(_emailController.text.trim(), _otpController.text.trim());
      if (success && mounted) {
        Navigator.pushReplacementNamed(context, '/home');
      } else {
        _showError('Invalid or expired OTP');
      }
      return;
    }

    if (_showOTP) {
      final success = await auth.sendOTP(_emailController.text.trim());
      if (success) {
        setState(() => _otpSent = true);
        _showSnackbar('OTP sent to your email');
      } else {
        _showError('Failed to send OTP');
      }
      return;
    }

    if (_isLogin) {
      final success = await auth.login(_emailController.text.trim(), _passwordController.text);
      if (success && mounted) {
        Navigator.pushReplacementNamed(context, '/home');
      } else {
        _showError('Invalid credentials');
      }
    } else {
      final success = await auth.register(_emailController.text.trim(), _passwordController.text);
      if (success && mounted) {
        Navigator.pushReplacementNamed(context, '/home');
      } else {
        _showError('Registration failed');
      }
    }
  }

  void _showError(String msg) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(msg)));
  }

  void _showSnackbar(String msg) {
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(msg)));
  }

  @override
  Widget build(BuildContext context) {
    final auth = context.watch<AuthProvider>();

    return Scaffold(
      body: SafeArea(
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(24),
            child: Column(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                const Icon(Icons.compare_arrows, size: 64, color: Color(0xFF6C63FF)),
                const SizedBox(height: 16),
                Text('Give & Get', style: Theme.of(context).textTheme.headlineMedium?.copyWith(fontWeight: FontWeight.bold)),
                const SizedBox(height: 8),
                Text('Purposeful Networking', style: Theme.of(context).textTheme.bodyLarge?.copyWith(color: Colors.grey)),
                const SizedBox(height: 48),

                TextField(
                  controller: _emailController,
                  decoration: const InputDecoration(
                    labelText: 'Email',
                    prefixIcon: Icon(Icons.email_outlined),
                    border: OutlineInputBorder(),
                  ),
                  keyboardType: TextInputType.emailAddress,
                ),
                const SizedBox(height: 16),

                if (!_showOTP) ...[
                  TextField(
                    controller: _passwordController,
                    decoration: InputDecoration(
                      labelText: 'Password',
                      prefixIcon: const Icon(Icons.lock_outlined),
                      border: const OutlineInputBorder(),
                      suffix: TextButton(
                        onPressed: () => setState(() => _showOTP = true),
                        child: const Text('Use OTP'),
                      ),
                    ),
                    obscureText: true,
                  ),
                ],

                if (_showOTP && _otpSent) ...[
                  TextField(
                    controller: _otpController,
                    decoration: const InputDecoration(
                      labelText: 'Enter OTP',
                      prefixIcon: Icon(Icons.pin),
                      border: OutlineInputBorder(),
                    ),
                    keyboardType: TextInputType.number,
                    maxLength: 6,
                  ),
                ],

                const SizedBox(height: 24),

                SizedBox(
                  width: double.infinity,
                  child: ElevatedButton(
                    onPressed: auth.isLoading ? null : _handleAuth,
                    child: auth.isLoading
                        ? const SizedBox(height: 20, width: 20, child: CircularProgressIndicator(strokeWidth: 2))
                        : Text(
                            _showOTP
                                ? (_otpSent ? 'Verify OTP' : 'Send OTP')
                                : (_isLogin ? 'Sign In' : 'Create Account'),
                          ),
                  ),
                ),

                if (!_showOTP) ...[
                  const SizedBox(height: 16),
                  TextButton(
                    onPressed: () => setState(() => _isLogin = !_isLogin),
                    child: Text(_isLogin ? 'Need an account? Register' : 'Already have an account? Sign In'),
                  ),
                ],

                if (_showOTP) ...[
                  const SizedBox(height: 16),
                  TextButton(
                    onPressed: () => setState(() {
                      _showOTP = false;
                      _otpSent = false;
                      _otpController.clear();
                    }),
                    child: const Text('Back to password login'),
                  ),
                ],

                const SizedBox(height: 32),
                const Row(
                  children: [
                    Expanded(child: Divider()),
                    Padding(
                      padding: EdgeInsets.symmetric(horizontal: 16),
                      child: Text('OR'),
                    ),
                    Expanded(child: Divider()),
                  ],
                ),
                const SizedBox(height: 24),

                OutlinedButton.icon(
                  onPressed: () {},
                  icon: const Icon(Icons.g_mobiledata),
                  label: const Text('Continue with Google'),
                  style: OutlinedButton.styleFrom(
                    minimumSize: const Size(double.infinity, 48),
                  ),
                ),
                const SizedBox(height: 12),
                OutlinedButton.icon(
                  onPressed: () {},
                  icon: const Icon(Icons.apple),
                  label: const Text('Continue with Apple'),
                  style: OutlinedButton.styleFrom(
                    minimumSize: const Size(double.infinity, 48),
                  ),
                ),
                const SizedBox(height: 12),
                TextButton(
                  onPressed: () {
                    context.read<AuthProvider>().becomeOrganizer();
                    Navigator.pushReplacementNamed(context, '/home');
                  },
                  child: const Text('Skip to Home'),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

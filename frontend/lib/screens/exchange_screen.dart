import 'dart:async';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../providers/match_provider.dart';

class ExchangeScreen extends StatefulWidget {
  final String matchId;
  final String eventId;
  const ExchangeScreen({super.key, required this.matchId, required this.eventId});

  @override
  State<ExchangeScreen> createState() => _ExchangeScreenState();
}

class _ExchangeScreenState extends State<ExchangeScreen> {
  int _seconds = 0;
  Timer? _timer;
  bool _exchangeStarted = false;
  bool _feedbackSubmitted = false;
  bool _contactsShared = false;
  String? _exchangeId;

  @override
  void initState() {
    super.initState();
    _startExchange();
  }

  @override
  void dispose() {
    _timer?.cancel();
    super.dispose();
  }

  Future<void> _startExchange() async {
    final result = await context.read<MatchProvider>().startExchange(widget.matchId, widget.eventId);
    if (result != null && mounted) {
      setState(() {
        _exchangeStarted = true;
        _exchangeId = result['exchange_id'];
      });
      _startTimer();
    }
  }

  void _startTimer() {
    _timer = Timer.periodic(const Duration(seconds: 1), (timer) {
      setState(() => _seconds++);
    });
  }

  String get _formattedTime {
    final min = (_seconds ~/ 60).toString().padLeft(2, '0');
    final sec = (_seconds % 60).toString().padLeft(2, '0');
    return '$min:$sec';
  }

  Future<void> _endExchange() async {
    _timer?.cancel();
    if (_exchangeId != null) {
      await context.read<MatchProvider>().endExchange(_exchangeId!);
    }
    setState(() => _exchangeStarted = false);
    _showFeedbackDialog();
  }

  void _showFeedbackDialog() {
    bool happened = true;
    int usefulness = 3;
    bool helpDelivered = false;
    bool stayConnected = false;
    bool followUp = false;

    showDialog(
      context: context,
      barrierDismissible: false,
      builder: (context) => StatefulBuilder(
        builder: (context, setDialogState) => AlertDialog(
          title: const Text('How was the conversation?'),
          content: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                SwitchListTile(
                  title: const Text('Conversation happened?'),
                  value: happened,
                  onChanged: (v) => setDialogState(() => happened = v),
                ),
                const Text('Usefulness (1-5):'),
                Slider(
                  value: usefulness.toDouble(),
                  min: 1,
                  max: 5,
                  divisions: 4,
                  onChanged: (v) => setDialogState(() => usefulness = v.toInt()),
                ),
                Text('$usefulness/5', style: const TextStyle(color: Colors.grey)),
                SwitchListTile(
                  title: const Text('Help was delivered?'),
                  value: helpDelivered,
                  onChanged: (v) => setDialogState(() => helpDelivered = v),
                ),
                SwitchListTile(
                  title: const Text('Want to stay connected?'),
                  value: stayConnected,
                  onChanged: (v) => setDialogState(() => stayConnected = v),
                ),
                SwitchListTile(
                  title: const Text('Follow-up agreed?'),
                  value: followUp,
                  onChanged: (v) => setDialogState(() => followUp = v),
                ),
              ],
            ),
          ),
          actions: [
            TextButton(
              onPressed: () async {
                if (_exchangeId != null) {
                  await context.read<MatchProvider>().submitFeedback(_exchangeId!, {
                    'conversation_happened': happened,
                    'usefulness': usefulness,
                    'help_delivered': helpDelivered,
                    'stay_connected': stayConnected,
                    'follow_up_agreed': followUp,
                    'safety_concerns': false,
                  });
                }
                setState(() => _feedbackSubmitted = true);
                Navigator.pop(context);
                _showContactShareDialog();
              },
              child: const Text('Submit'),
            ),
          ],
        ),
      ),
    );
  }

  void _showContactShareDialog() {
    final nameCtrl = TextEditingController();
    final emailCtrl = TextEditingController();

    showDialog(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Share Contacts?'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Text('Share your contact info with your match?'),
            const SizedBox(height: 16),
            TextField(controller: nameCtrl, decoration: const InputDecoration(labelText: 'Your Name', border: OutlineInputBorder())),
            const SizedBox(height: 8),
            TextField(controller: emailCtrl, decoration: const InputDecoration(labelText: 'Email', border: OutlineInputBorder())),
            const SizedBox(height: 16),
            TextField(
              decoration: const InputDecoration(labelText: 'Follow-up commitment (optional)', border: OutlineInputBorder()),
            ),
          ],
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(context), child: const Text('Skip')),
          ElevatedButton(
            onPressed: () async {
              if (_exchangeId != null) {
                await context.read<MatchProvider>().shareContacts(_exchangeId!, true, '');
              }
              setState(() => _contactsShared = true);
              Navigator.pop(context);
              if (mounted) {
                ScaffoldMessenger.of(context).showSnackBar(
                  const SnackBar(content: Text('Exchange completed! Check your connections.')),
                );
                Navigator.pop(context);
              }
            },
            child: const Text('Share'),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('Conversation'),
        automaticallyImplyLeading: false,
      ),
      body: Center(
        child: Padding(
          padding: const EdgeInsets.all(32),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              const Icon(Icons.chat_bubble_outline, size: 64, color: Color(0xFF6C63FF)),
              const SizedBox(height: 24),
              Text(
                'Your conversation is happening now!',
                style: Theme.of(context).textTheme.titleLarge,
                textAlign: TextAlign.center,
              ),
              const SizedBox(height: 8),
              const Text(
                'Discuss your Give & Get. Help each other.',
                textAlign: TextAlign.center,
                style: TextStyle(color: Colors.grey),
              ),
              const SizedBox(height: 32),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 32, vertical: 16),
                decoration: BoxDecoration(
                  color: Theme.of(context).colorScheme.primaryContainer,
                  borderRadius: BorderRadius.circular(16),
                ),
                child: Text(
                  _formattedTime,
                  style: const TextStyle(fontSize: 48, fontWeight: FontWeight.bold, fontFamily: 'monospace'),
                ),
              ),
              const SizedBox(height: 8),
              Text(
                '${_seconds ~/ 60} min ${_seconds % 60} sec',
                style: const TextStyle(color: Colors.grey),
              ),
              const SizedBox(height: 48),
              SizedBox(
                width: double.infinity,
                child: ElevatedButton.icon(
                  onPressed: _endExchange,
                  icon: const Icon(Icons.stop),
                  label: const Text('End Conversation'),
                  style: ElevatedButton.styleFrom(
                    backgroundColor: Colors.red,
                    foregroundColor: Colors.white,
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../services/api_service.dart';

class GiveGetScreen extends StatefulWidget {
  final String eventId;
  const GiveGetScreen({super.key, required this.eventId});

  @override
  State<GiveGetScreen> createState() => _GiveGetScreenState();
}

class _GiveGetScreenState extends State<GiveGetScreen> {
  final _giveTitleCtrl = TextEditingController();
  final _giveDescCtrl = TextEditingController();
  final _giveTimeCtrl = TextEditingController();
  final _giveFormatCtrl = TextEditingController();

  final _getTitleCtrl = TextEditingController();
  final _getDescCtrl = TextEditingController();
  final _getOutcomeCtrl = TextEditingController();
  final _getContextCtrl = TextEditingController();

  String? _giveCategory;
  String? _getCategory;
  bool _saving = false;

  final List<String> _categories = [
    'Product', 'Engineering', 'Design', 'Marketing', 'Sales',
    'Fundraising', 'Hiring', 'Leadership', 'Startup', 'Introductions', 'Personal Development',
  ];

  @override
  void dispose() {
    _giveTitleCtrl.dispose();
    _giveDescCtrl.dispose();
    _giveTimeCtrl.dispose();
    _giveFormatCtrl.dispose();
    _getTitleCtrl.dispose();
    _getDescCtrl.dispose();
    _getOutcomeCtrl.dispose();
    _getContextCtrl.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (_giveTitleCtrl.text.isEmpty || _getTitleCtrl.text.isEmpty) {
      ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('Give and Get titles required')));
      return;
    }

    setState(() => _saving = true);
    final api = ApiService();
    try {
      await api.post('/gives', {
        'event_id': widget.eventId,
        'title': _giveTitleCtrl.text,
        'description': _giveDescCtrl.text,
        'category_id': _giveCategory,
        'time_required': _giveTimeCtrl.text,
        'format': _giveFormatCtrl.text,
      });
      await api.post('/gets', {
        'event_id': widget.eventId,
        'title': _getTitleCtrl.text,
        'description': _getDescCtrl.text,
        'category_id': _getCategory,
        'desired_outcome': _getOutcomeCtrl.text,
        'context': _getContextCtrl.text,
      });
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('Give & Get submitted!')));
        Navigator.pop(context);
      }
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text('Error: $e')));
      }
    } finally {
      setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Give & Get')),
      body: SingleChildScrollView(
        padding: const EdgeInsets.all(24),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('What can you GIVE?', style: Theme.of(context).textTheme.titleLarge?.copyWith(fontWeight: FontWeight.bold)),
            const SizedBox(height: 16),
            TextField(
              controller: _giveTitleCtrl,
              decoration: const InputDecoration(labelText: 'Title *', hintText: 'e.g., Product Strategy Advice', border: OutlineInputBorder()),
            ),
            const SizedBox(height: 12),
            TextField(
              controller: _giveDescCtrl,
              decoration: const InputDecoration(labelText: 'Description', border: OutlineInputBorder()),
              maxLines: 3,
            ),
            const SizedBox(height: 12),
            DropdownButtonFormField<String>(
              value: _giveCategory,
              decoration: const InputDecoration(labelText: 'Category', border: OutlineInputBorder()),
              items: _categories.map((c) => DropdownMenuItem(value: c, child: Text(c))).toList(),
              onChanged: (v) => setState(() => _giveCategory = v),
            ),
            const SizedBox(height: 12),
            TextField(
              controller: _giveTimeCtrl,
              decoration: const InputDecoration(labelText: 'Time Required', hintText: 'e.g., 15-30 min', border: OutlineInputBorder()),
            ),
            const SizedBox(height: 12),
            TextField(
              controller: _giveFormatCtrl,
              decoration: const InputDecoration(labelText: 'Format', hintText: 'e.g., 1:1 chat, demo, feedback', border: OutlineInputBorder()),
            ),

            const SizedBox(height: 32),
            Divider(),
            const SizedBox(height: 16),

            Text('What do you want to GET?', style: Theme.of(context).textTheme.titleLarge?.copyWith(fontWeight: FontWeight.bold)),
            const SizedBox(height: 16),
            TextField(
              controller: _getTitleCtrl,
              decoration: const InputDecoration(labelText: 'Title *', hintText: 'e.g., Startup Fundraising Advice', border: OutlineInputBorder()),
            ),
            const SizedBox(height: 12),
            TextField(
              controller: _getDescCtrl,
              decoration: const InputDecoration(labelText: 'Description', border: OutlineInputBorder()),
              maxLines: 3,
            ),
            const SizedBox(height: 12),
            DropdownButtonFormField<String>(
              value: _getCategory,
              decoration: const InputDecoration(labelText: 'Category', border: OutlineInputBorder()),
              items: _categories.map((c) => DropdownMenuItem(value: c, child: Text(c))).toList(),
              onChanged: (v) => setState(() => _getCategory = v),
            ),
            const SizedBox(height: 12),
            TextField(
              controller: _getOutcomeCtrl,
              decoration: const InputDecoration(labelText: 'Desired Outcome', border: OutlineInputBorder()),
            ),
            const SizedBox(height: 12),
            TextField(
              controller: _getContextCtrl,
              decoration: const InputDecoration(labelText: 'Context', border: OutlineInputBorder()),
              maxLines: 2,
            ),

            const SizedBox(height: 32),
            SizedBox(
              width: double.infinity,
              child: ElevatedButton.icon(
                onPressed: _saving ? null : _submit,
                icon: _saving
                    ? const SizedBox(height: 20, width: 20, child: CircularProgressIndicator(strokeWidth: 2))
                    : const Icon(Icons.check),
                label: Text(_saving ? 'Submitting...' : 'Submit Give & Get'),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

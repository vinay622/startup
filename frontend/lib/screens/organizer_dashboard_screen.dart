import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../providers/event_provider.dart';
import '../services/api_service.dart';

class OrganizerDashboardScreen extends StatefulWidget {
  final String eventId;
  const OrganizerDashboardScreen({super.key, required this.eventId});

  @override
  State<OrganizerDashboardScreen> createState() => _OrganizerDashboardScreenState();
}

class _OrganizerDashboardScreenState extends State<OrganizerDashboardScreen> {
  Map<String, dynamic>? _dashboard;
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _fetchDashboard();
  }

  Future<void> _fetchDashboard() async {
    setState(() => _loading = true);
    try {
      final api = ApiService();
      final res = await api.get('/events/${widget.eventId}/dashboard');
      setState(() => _dashboard = res);
    } catch (e) {
      // ignore
    } finally {
      setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final eventProv = context.watch<EventProvider>();
    final event = eventProv.currentEvent;

    return Scaffold(
      appBar: AppBar(title: Text(event?['title'] ?? 'Dashboard')),
      body: _loading
          ? const Center(child: CircularProgressIndicator())
          : RefreshIndicator(
              onRefresh: _fetchDashboard,
              child: ListView(
                padding: const EdgeInsets.all(16),
                children: [
                  // Event status controls
                  Card(
                    child: Padding(
                      padding: const EdgeInsets.all(16),
                      child: Column(
                        children: [
                          Text('Event Control', style: Theme.of(context).textTheme.titleMedium),
                          const SizedBox(height: 12),
                          _buildStatusButtons(),
                        ],
                      ),
                    ),
                  ),
                  const SizedBox(height: 16),

                  // Stats grid
                  if (_dashboard != null) ...[
                    _buildStatGrid(),
                    const SizedBox(height: 16),
                    _buildCategoryAnalytics(),
                  ],

                  const SizedBox(height: 16),

                  // Participants
                  Card(
                    child: Padding(
                      padding: const EdgeInsets.all(16),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text('Participants', style: Theme.of(context).textTheme.titleMedium),
                          const SizedBox(height: 8),
                          SizedBox(
                            height: 200,
                            child: _buildParticipantList(),
                          ),
                        ],
                      ),
                    ),
                  ),

                  const SizedBox(height: 16),

                  // Actions
                  Card(
                    child: Padding(
                      padding: const EdgeInsets.all(16),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text('Actions', style: Theme.of(context).textTheme.titleMedium),
                          const SizedBox(height: 12),
                          ListTile(
                            leading: const Icon(Icons.compare_arrows),
                            title: const Text('Start Matching Round'),
                            subtitle: const Text('Launch a new matching round'),
                            trailing: const Icon(Icons.arrow_forward),
                            onTap: () async {
                              final api = ApiService();
                              try {
                                await api.post('/events/${widget.eventId}/matching/start', {});
                                if (mounted) {
                                  ScaffoldMessenger.of(context).showSnackBar(
                                    const SnackBar(content: Text('Matching started!')),
                                  );
                                }
                              } catch (e) {
                                if (mounted) {
                                  ScaffoldMessenger.of(context).showSnackBar(
                                    SnackBar(content: Text('Error: $e')),
                                  );
                                }
                              }
                            },
                          ),
                          const Divider(),
                          ListTile(
                            leading: const Icon(Icons.campaign),
                            title: const Text('Send Announcement'),
                            subtitle: const Text('Message all participants'),
                            trailing: const Icon(Icons.arrow_forward),
                            onTap: () => _showAnnouncementDialog(),
                          ),
                          const Divider(),
                          ListTile(
                            leading: const Icon(Icons.share),
                            title: const Text('Share Join Code'),
                            subtitle: Text('Code: ${event?['join_code'] ?? ''}'),
                            trailing: const Icon(Icons.copy),
                            onTap: () {
                              ScaffoldMessenger.of(context).showSnackBar(
                                SnackBar(content: Text('Code: ${event?['join_code'] ?? ''}')),
                              );
                            },
                          ),
                        ],
                      ),
                    ),
                  ),
                ],
              ),
            ),
    );
  }

  Widget _buildStatusButtons() {
    final event = context.read<EventProvider>().currentEvent;
    final status = event?['status'] ?? 'draft';
    final eventProv = context.read<EventProvider>();

    final transitions = {
      'draft': ['published', 'cancelled'],
      'published': ['registration_open', 'cancelled'],
      'registration_open': ['registration_closed', 'live', 'cancelled'],
      'registration_closed': ['live', 'cancelled'],
      'live': ['paused', 'completed'],
      'paused': ['live', 'completed'],
    };

    final available = transitions[status] ?? [];
    return Wrap(
      spacing: 8,
      runSpacing: 8,
      children: available.map((s) {
        return ActionChip(
          label: Text(s.replaceAll('_', ' ')),
          onPressed: () {
            eventProv.updateEventStatus(widget.eventId, s);
          },
          avatar: Icon(Icons.arrow_forward, size: 16),
        );
      }).toList(),
    );
  }

  Widget _buildStatGrid() {
    final d = _dashboard!;
    return GridView.count(
      crossAxisCount: 2,
      shrinkWrap: true,
      physics: const NeverScrollableScrollPhysics(),
      childAspectRatio: 1.5,
      mainAxisSpacing: 8,
      crossAxisSpacing: 8,
      children: [
        _statCard('Participants', '${d['approved_participants'] ?? 0}', Icons.people, Colors.blue),
        _statCard('Active Sessions', '${d['active_sessions'] ?? 0}', Icons.chat, Colors.green),
        _statCard('Exchanges', '${d['completed_exchanges'] ?? 0}', Icons.check_circle, Colors.teal),
        _statCard('Feedback Rate', '${(d['feedback_rate'] ?? 0).toStringAsFixed(0)}%', Icons.rate_review, Colors.orange),
        _statCard('With Gives', '${d['with_gives'] ?? 0}', Icons.card_giftcard, Colors.purple),
        _statCard('With Gets', '${d['with_gets'] ?? 0}', Icons.shopping_cart, Colors.indigo),
        _statCard('Unmatched', '${d['unmatched_users'] ?? 0}', Icons.person_off, Colors.red),
        _statCard('Reports', '${d['open_reports'] ?? 0}', Icons.flag, Colors.orange),
      ],
    );
  }

  Widget _statCard(String label, String value, IconData icon, Color color) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            Icon(icon, color: color, size: 24),
            const SizedBox(height: 4),
            Text(value, style: TextStyle(fontSize: 20, fontWeight: FontWeight.bold, color: color)),
            Text(label, style: const TextStyle(fontSize: 11, color: Colors.grey)),
          ],
        ),
      ),
    );
  }

  Widget _buildCategoryAnalytics() {
    final categories = _dashboard?['category_analytics'] as List<dynamic>? ?? [];
    if (categories.isEmpty) return const SizedBox.shrink();

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('Category Distribution', style: Theme.of(context).textTheme.titleMedium),
            const SizedBox(height: 12),
            SizedBox(
              height: categories.length * 48.0,
              child: ListView.builder(
                physics: const NeverScrollableScrollPhysics(),
                itemCount: categories.length,
                itemBuilder: (context, index) {
                  final c = categories[index] as Map<String, dynamic>;
                  final total = ((c['give_count'] ?? 0) as int) + ((c['get_count'] ?? 0) as int);
                  return Padding(
                    padding: const EdgeInsets.symmetric(vertical: 4),
                    child: Row(
                      children: [
                        SizedBox(width: 120, child: Text(c['name'] ?? '', style: const TextStyle(fontSize: 12))),
                        const Spacer(),
                        Text('G:${c['give_count'] ?? 0}', style: const TextStyle(fontSize: 12, color: Colors.green)),
                        const SizedBox(width: 8),
                        Text('R:${c['get_count'] ?? 0}', style: const TextStyle(fontSize: 12, color: Colors.blue)),
                      ],
                    ),
                  );
                },
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildParticipantList() {
    return FutureBuilder(
      future: ApiService().get('/events/${widget.eventId}/participants'),
      builder: (context, snapshot) {
        if (!snapshot.hasData) return const Center(child: CircularProgressIndicator());
        final participants = (snapshot.data?['participants'] as List<dynamic>? ?? []);
        if (participants.isEmpty) return const Center(child: Text('No participants yet'));

        return ListView.builder(
          itemCount: participants.length,
          itemBuilder: (context, index) {
            final p = participants[index] as Map<String, dynamic>;
            final user = p['user'] as Map<String, dynamic>? ?? {};
            return ListTile(
              dense: true,
              leading: CircleAvatar(
                radius: 16,
                child: Text((user['name']?.toString() ?? '?').substring(0, 1)),
              ),
              title: Text(user['name'] ?? '', style: const TextStyle(fontSize: 13)),
              subtitle: Text(p['status'] ?? '', style: const TextStyle(fontSize: 11)),
              trailing: p['status'] == 'pending'
                  ? TextButton(
                      onPressed: () {
                        context.read<EventProvider>().approveParticipant(widget.eventId, user['id']);
                      },
                      child: const Text('Approve'),
                    )
                  : null,
            );
          },
        );
      },
    );
  }

  void _showAnnouncementDialog() {
    final ctrl = TextEditingController();
    showDialog(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Send Announcement'),
        content: TextField(
          controller: ctrl,
          decoration: const InputDecoration(
            hintText: 'Message to all participants...',
            border: OutlineInputBorder(),
          ),
          maxLines: 3,
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(context), child: const Text('Cancel')),
          ElevatedButton(
            onPressed: () async {
              try {
                await ApiService().post('/events/${widget.eventId}/announcement', {'message': ctrl.text});
                if (context.mounted) {
                  ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('Announcement sent')));
                }
              } catch (e) {
                // ignore
              }
              Navigator.pop(context);
            },
            child: const Text('Send'),
          ),
        ],
      ),
    );
  }
}

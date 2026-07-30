import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../providers/event_provider.dart';
import '../providers/auth_provider.dart';

class EventDetailScreen extends StatefulWidget {
  final String eventId;
  const EventDetailScreen({super.key, required this.eventId});

  @override
  State<EventDetailScreen> createState() => _EventDetailScreenState();
}

class _EventDetailScreenState extends State<EventDetailScreen> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      context.read<EventProvider>().fetchEvent(widget.eventId);
    });
  }

  @override
  Widget build(BuildContext context) {
    final event = context.watch<EventProvider>().currentEvent;
    final auth = context.watch<AuthProvider>();

    if (event == null) {
      return Scaffold(
        appBar: AppBar(),
        body: const Center(child: CircularProgressIndicator()),
      );
    }

    final isOrganizer = event['organizer_id'] == auth.userId;

    return Scaffold(
      appBar: AppBar(title: Text(event['title'] ?? 'Event')),
      body: SingleChildScrollView(
        padding: const EdgeInsets.all(24),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            _buildStatusBanner(event['status'] ?? ''),
            const SizedBox(height: 24),
            Text(event['title'] ?? '', style: Theme.of(context).textTheme.headlineSmall?.copyWith(fontWeight: FontWeight.bold)),
            const SizedBox(height: 8),
            if (event['description'] != null && event['description'].toString().isNotEmpty)
              Text(event['description'], style: TextStyle(color: Colors.grey[600], fontSize: 16)),
            const SizedBox(height: 24),

            _buildInfoRow(Icons.people, '${event['member_count'] ?? 0} participants'),
            if (event['venue'] != null && event['venue'].toString().isNotEmpty)
              _buildInfoRow(Icons.location_on, event['venue']),
            if (event['event_date'] != null)
              _buildInfoRow(Icons.calendar_today, event['event_date'].toString().substring(0, 10)),
            _buildInfoRow(Icons.timer, '${event['round_duration_minutes']} min rounds'),
            _buildInfoRow(Icons.repeat, '${event['num_rounds']} rounds'),

            const SizedBox(height: 32),

            Row(
              children: [
                Expanded(
                  child: ElevatedButton.icon(
                    onPressed: () {
                      Navigator.pushNamed(context, '/event-lobby', arguments: {'event_id': widget.eventId});
                    },
                    icon: const Icon(Icons.login),
                    label: const Text('Enter Event'),
                  ),
                ),
                if (isOrganizer) ...[
                  const SizedBox(width: 12),
                  Expanded(
                    child: OutlinedButton.icon(
                      onPressed: () {
                        Navigator.pushNamed(context, '/organizer-dashboard', arguments: {'event_id': widget.eventId});
                      },
                      icon: const Icon(Icons.dashboard),
                      label: const Text('Dashboard'),
                    ),
                  ),
                ],
              ],
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildStatusBanner(String status) {
    final color = switch (status) {
      'live' => Colors.green,
      'registration_open' => Colors.blue,
      'completed' => Colors.teal,
      'draft' => Colors.grey,
      _ => Colors.orange,
    };
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(vertical: 8, horizontal: 16),
      decoration: BoxDecoration(color: color.withOpacity(0.1), borderRadius: BorderRadius.circular(8)),
      child: Text(status.replaceAll('_', ' ').toUpperCase(),
          style: TextStyle(color: color, fontWeight: FontWeight.bold, fontSize: 12)),
    );
  }

  Widget _buildInfoRow(IconData icon, String text) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 6),
      child: Row(
        children: [
          Icon(icon, size: 18, color: Colors.grey),
          const SizedBox(width: 8),
          Text(text, style: const TextStyle(fontSize: 14)),
        ],
      ),
    );
  }
}

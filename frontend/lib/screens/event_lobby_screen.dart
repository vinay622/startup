import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../providers/event_provider.dart';

class EventLobbyScreen extends StatefulWidget {
  final String eventId;
  const EventLobbyScreen({super.key, required this.eventId});

  @override
  State<EventLobbyScreen> createState() => _EventLobbyScreenState();
}

class _EventLobbyScreenState extends State<EventLobbyScreen> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      context.read<EventProvider>().fetchEvent(widget.eventId);
      context.read<EventProvider>().fetchParticipants(widget.eventId);
    });
  }

  @override
  Widget build(BuildContext context) {
    final event = context.watch<EventProvider>().currentEvent;
    final participants = context.watch<EventProvider>().participants;

    return Scaffold(
      appBar: AppBar(title: Text(event?['title'] ?? 'Event Lobby')),
      body: participants.isEmpty
          ? const Center(child: CircularProgressIndicator())
          : ListView(
              padding: const EdgeInsets.all(16),
              children: [
                Card(
                  child: Padding(
                    padding: const EdgeInsets.all(16),
                    child: Column(
                      children: [
                        Text('Ready to Network?', style: Theme.of(context).textTheme.titleLarge),
                        const SizedBox(height: 8),
                        Text('${participants.length} participants ready'),
                        const SizedBox(height: 16),
                        Row(
                          mainAxisAlignment: MainAxisAlignment.spaceEvenly,
                          children: [
                            _buildStat('Participants', '${participants.length}'),
                            _buildStat('Gives', '${participants.where((p) => p['has_gives'] == true).length}'),
                            _buildStat('Gets', '${participants.where((p) => p['has_gets'] == true).length}'),
                          ],
                        ),
                        const SizedBox(height: 16),
                        SizedBox(
                          width: double.infinity,
                          child: ElevatedButton.icon(
                            onPressed: () {
                              Navigator.pushNamed(context, '/give-get', arguments: {'event_id': widget.eventId});
                            },
                            icon: const Icon(Icons.edit),
                            label: const Text('Set Your Give & Get'),
                          ),
                        ),
                        const SizedBox(height: 8),
                        SizedBox(
                          width: double.infinity,
                          child: ElevatedButton.icon(
                            onPressed: () {
                              Navigator.pushNamed(context, '/matches', arguments: {'event_id': widget.eventId});
                            },
                            icon: const Icon(Icons.compare_arrows),
                            label: const Text('View Matches'),
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
                const SizedBox(height: 16),
                Text('Participants', style: Theme.of(context).textTheme.titleMedium),
                const SizedBox(height: 8),
                ...participants.map((p) => _buildParticipantCard(p)),
              ],
            ),
    );
  }

  Widget _buildStat(String label, String value) {
    return Column(
      children: [
        Text(value, style: const TextStyle(fontSize: 24, fontWeight: FontWeight.bold)),
        Text(label, style: const TextStyle(color: Colors.grey)),
      ],
    );
  }

  Widget _buildParticipantCard(Map<String, dynamic> participant) {
    final user = participant['user'] as Map<String, dynamic>? ?? {};
    return Card(
      margin: const EdgeInsets.only(bottom: 8),
      child: ListTile(
        leading: CircleAvatar(
          backgroundColor: Theme.of(context).colorScheme.primaryContainer,
          child: Text(
            (user['name']?.toString() ?? '?').substring(0, 1).toUpperCase(),
          ),
        ),
        title: Text(user['name'] ?? 'Unknown'),
        subtitle: Text(user['headline'] ?? user['organization'] ?? ''),
        trailing: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (participant['has_gives'] == true)
              const Chip(label: Text('G', style: TextStyle(fontSize: 10)), visualDensity: VisualDensity.compact),
            if (participant['has_gets'] == true)
              const Chip(label: Text('R', style: TextStyle(fontSize: 10)), visualDensity: VisualDensity.compact),
          ],
        ),
      ),
    );
  }
}

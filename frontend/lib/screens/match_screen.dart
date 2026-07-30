import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../providers/match_provider.dart';

class MatchScreen extends StatefulWidget {
  final String eventId;
  const MatchScreen({super.key, required this.eventId});

  @override
  State<MatchScreen> createState() => _MatchScreenState();
}

class _MatchScreenState extends State<MatchScreen> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      context.read<MatchProvider>().fetchMatches(widget.eventId);
    });
  }

  @override
  Widget build(BuildContext context) {
    final matchProv = context.watch<MatchProvider>();

    return Scaffold(
      appBar: AppBar(title: const Text('Matches')),
      body: RefreshIndicator(
        onRefresh: () => matchProv.fetchMatches(widget.eventId),
        child: matchProv.isLoading
            ? const Center(child: CircularProgressIndicator())
            : matchProv.matches.isEmpty
                ? Center(
                    child: Column(
                      mainAxisAlignment: MainAxisAlignment.center,
                      children: [
                        Icon(Icons.compare_arrows, size: 80, color: Colors.grey[300]),
                        const SizedBox(height: 16),
                        const Text('No matches yet', style: TextStyle(fontSize: 18, color: Colors.grey)),
                        const SizedBox(height: 24),
                        ElevatedButton.icon(
                          onPressed: () async {
                            final success = await matchProv.startMatching(widget.eventId);
                            if (success) {
                              await matchProv.fetchMatches(widget.eventId);
                            } else if (mounted) {
                              ScaffoldMessenger.of(context).showSnackBar(
                                const SnackBar(content: Text('Start matching from organizer dashboard')),
                              );
                            }
                          },
                          icon: const Icon(Icons.play_arrow),
                          label: const Text('Start Matching'),
                        ),
                      ],
                    ),
                  )
                : ListView.builder(
                    padding: const EdgeInsets.all(16),
                    itemCount: matchProv.matches.length,
                    itemBuilder: (context, index) {
                      final match = matchProv.matches[index];
                      return _buildMatchCard(match, matchProv);
                    },
                  ),
      ),
    );
  }

  Widget _buildMatchCard(Map<String, dynamic> match, MatchProvider matchProv) {
    final status = match['status'] ?? '';
    final isPending = status == 'proposed';

    return Card(
      margin: const EdgeInsets.only(bottom: 16),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                CircleAvatar(
                  backgroundColor: Theme.of(context).colorScheme.primaryContainer,
                  child: Text(
                    (match['other_name']?.toString() ?? '?').substring(0, 1).toUpperCase(),
                  ),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(match['other_name'] ?? 'Unknown', style: const TextStyle(fontWeight: FontWeight.bold)),
                      if (match['other_headline'] != null)
                        Text(match['other_headline'], style: TextStyle(color: Colors.grey[600], fontSize: 12)),
                    ],
                  ),
                ),
                _buildMatchStatusChip(status),
              ],
            ),
            if (match['score_explanation'] != null) ...[
              const SizedBox(height: 12),
              Container(
                padding: const EdgeInsets.all(8),
                decoration: BoxDecoration(
                  color: Colors.green.withOpacity(0.05),
                  borderRadius: BorderRadius.circular(8),
                ),
                child: Row(
                  children: [
                    const Icon(Icons.lightbulb, size: 16, color: Colors.green),
                    const SizedBox(width: 8),
                    Expanded(
                      child: Text(
                        match['score_explanation'],
                        style: const TextStyle(fontSize: 12, color: Colors.green),
                      ),
                    ),
                  ],
                ),
              ),
            ],
            if (match['give_title'] != null || match['get_title'] != null) ...[
              const SizedBox(height: 12),
              if (match['give_title'] != null)
                Text('Give: ${match['give_title']}', style: const TextStyle(fontSize: 13)),
              if (match['get_title'] != null)
                Text('Get: ${match['get_title']}', style: const TextStyle(fontSize: 13)),
            ],
            if (isPending) ...[
              const SizedBox(height: 16),
              Row(
                children: [
                  Expanded(
                    child: ElevatedButton.icon(
                      onPressed: () {
                        matchProv.respondToMatch(match['id'], 'accept');
                      },
                      icon: const Icon(Icons.check, size: 18),
                      label: const Text('Accept'),
                      style: ElevatedButton.styleFrom(backgroundColor: Colors.green, foregroundColor: Colors.white),
                    ),
                  ),
                  const SizedBox(width: 8),
                  Expanded(
                    child: OutlinedButton.icon(
                      onPressed: () {
                        matchProv.respondToMatch(match['id'], 'skip');
                      },
                      icon: const Icon(Icons.close, size: 18),
                      label: const Text('Skip'),
                      style: OutlinedButton.styleFrom(foregroundColor: Colors.grey),
                    ),
                  ),
                ],
              ),
            ],
            if (status == 'accepted' || status == 'active')
              Padding(
                padding: const EdgeInsets.only(top: 12),
                child: SizedBox(
                  width: double.infinity,
                  child: ElevatedButton.icon(
                    onPressed: () {
                      Navigator.pushNamed(context, '/exchange', arguments: {
                        'match_id': match['id'],
                        'event_id': widget.eventId,
                      });
                    },
                    icon: const Icon(Icons.chat),
                    label: const Text('Start Conversation'),
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }

  Widget _buildMatchStatusChip(String status) {
    final colors = {
      'proposed': Colors.orange,
      'accepted': Colors.green,
      'active': Colors.blue,
      'completed': Colors.teal,
      'skipped': Colors.grey,
      'declined': Colors.red,
    };
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
      decoration: BoxDecoration(
        color: (colors[status] ?? Colors.grey).withOpacity(0.1),
        borderRadius: BorderRadius.circular(12),
      ),
      child: Text(
        status.toUpperCase(),
        style: TextStyle(fontSize: 10, color: colors[status] ?? Colors.grey, fontWeight: FontWeight.bold),
      ),
    );
  }
}

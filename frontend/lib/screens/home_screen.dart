import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../providers/auth_provider.dart';
import '../providers/event_provider.dart';
import '../providers/notification_provider.dart';

class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key});

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      context.read<EventProvider>().fetchEvents();
      context.read<NotificationProvider>().fetchNotifications();
    });
  }

  @override
  Widget build(BuildContext context) {
    final auth = context.watch<AuthProvider>();
    final events = context.watch<EventProvider>();
    final notifs = context.watch<NotificationProvider>();

    return Scaffold(
      appBar: AppBar(
        title: const Text('Give & Get'),
        actions: [
          Stack(
            children: [
              IconButton(
                icon: const Icon(Icons.notifications_outlined),
                onPressed: () => Navigator.pushNamed(context, '/notifications'),
              ),
              if (notifs.unreadCount > 0)
                Positioned(
                  right: 6,
                  top: 6,
                  child: Container(
                    padding: const EdgeInsets.all(4),
                    decoration: const BoxDecoration(
                      color: Colors.red,
                      shape: BoxShape.circle,
                    ),
                    child: Text(
                      '${notifs.unreadCount}',
                      style: const TextStyle(color: Colors.white, fontSize: 10),
                    ),
                  ),
                ),
            ],
          ),
          PopupMenuButton(
            itemBuilder: (context) => [
              PopupMenuItem(
                child: ListTile(
                  leading: const Icon(Icons.person),
                  title: const Text('Profile'),
                  onTap: () => Navigator.pushNamed(context, '/profile'),
                ),
              ),
              PopupMenuItem(
                child: ListTile(
                  leading: const Icon(Icons.link),
                  title: const Text('Connections'),
                  onTap: () => Navigator.pushNamed(context, '/connections'),
                ),
              ),
              if (auth.isOrganizer)
                PopupMenuItem(
                  child: ListTile(
                    leading: const Icon(Icons.add_circle),
                    title: const Text('Create Event'),
                    onTap: () => Navigator.pushNamed(context, '/create-event'),
                  ),
                ),
              PopupMenuItem(
                child: ListTile(
                  leading: const Icon(Icons.logout),
                  title: const Text('Logout'),
                  onTap: () {
                    auth.logout();
                    Navigator.pushReplacementNamed(context, '/auth');
                  },
                ),
              ),
            ],
          ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: () => events.fetchEvents(),
        child: events.isLoading
            ? const Center(child: CircularProgressIndicator())
            : events.events.isEmpty
                ? _buildEmptyState(auth)
                : _buildEventList(events),
      ),
    );
  }

  Widget _buildEmptyState(AuthProvider auth) {
    return Center(
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Icon(Icons.event_busy, size: 80, color: Colors.grey[300]),
          const SizedBox(height: 16),
          const Text('No events yet', style: TextStyle(fontSize: 18, color: Colors.grey)),
          const SizedBox(height: 8),
          const Text('Join an event with a code or create one'),
          const SizedBox(height: 24),
          if (auth.isOrganizer)
            ElevatedButton.icon(
              onPressed: () => Navigator.pushNamed(context, '/create-event'),
              icon: const Icon(Icons.add),
              label: const Text('Create Event'),
            ),
          const SizedBox(height: 12),
          OutlinedButton.icon(
            onPressed: () => _showJoinDialog(),
            icon: const Icon(Icons.qr_code_scanner),
            label: const Text('Join with Code'),
          ),
        ],
      ),
    );
  }

  Widget _buildEventList(EventProvider events) {
    return ListView.builder(
      padding: const EdgeInsets.all(16),
      itemCount: events.events.length,
      itemBuilder: (context, index) {
        final event = events.events[index];
        return Card(
          margin: const EdgeInsets.only(bottom: 16),
          child: InkWell(
            borderRadius: BorderRadius.circular(16),
            onTap: () {
              Navigator.pushNamed(context, '/event-detail', arguments: {'event_id': event['id']});
            },
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Expanded(
                        child: Text(
                          event['title'] ?? 'Untitled',
                          style: Theme.of(context).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.bold),
                        ),
                      ),
                      _buildStatusChip(event['status'] ?? ''),
                    ],
                  ),
                  const SizedBox(height: 8),
                  if (event['description'] != null && event['description'].toString().isNotEmpty)
                    Text(
                      event['description'],
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(color: Colors.grey[600]),
                    ),
                  const SizedBox(height: 12),
                  Row(
                    children: [
                      const Icon(Icons.calendar_today, size: 16, color: Colors.grey),
                      const SizedBox(width: 4),
                      Text(event['event_date'] ?? 'TBD', style: const TextStyle(fontSize: 12, color: Colors.grey)),
                      const Spacer(),
                      const Icon(Icons.people, size: 16, color: Colors.grey),
                      const SizedBox(width: 4),
                      Text('${event['member_count'] ?? 0} participants', style: const TextStyle(fontSize: 12, color: Colors.grey)),
                    ],
                  ),
                ],
              ),
            ),
          ),
        );
      },
    );
  }

  Widget _buildStatusChip(String status) {
    final colors = {
      'draft': Colors.grey,
      'published': Colors.blue,
      'registration_open': Colors.green,
      'registration_closed': Colors.orange,
      'live': Colors.red,
      'completed': Colors.teal,
      'cancelled': Colors.grey,
    };
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
      decoration: BoxDecoration(
        color: (colors[status] ?? Colors.grey).withOpacity(0.1),
        borderRadius: BorderRadius.circular(12),
      ),
      child: Text(
        status.replaceAll('_', ' ').toUpperCase(),
        style: TextStyle(
          fontSize: 10,
          color: colors[status] ?? Colors.grey,
          fontWeight: FontWeight.bold,
        ),
      ),
    );
  }

  void _showJoinDialog() {
    final controller = TextEditingController();
    showDialog(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Join Event'),
        content: TextField(
          controller: controller,
          decoration: const InputDecoration(
            labelText: 'Event Code',
            hintText: 'Enter 6-character code',
            border: OutlineInputBorder(),
          ),
          textCapitalization: TextCapitalization.characters,
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(context), child: const Text('Cancel')),
          ElevatedButton(
            onPressed: () async {
              final success = await context.read<EventProvider>().joinEvent(joinCode: controller.text.trim());
              if (success && context.mounted) {
                Navigator.pop(context);
                ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('Joined event!')));
              } else if (context.mounted) {
                ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('Invalid code')));
              }
            },
            child: const Text('Join'),
          ),
        ],
      ),
    );
  }
}

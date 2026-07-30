import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../providers/notification_provider.dart';

class NotificationsScreen extends StatelessWidget {
  const NotificationsScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final notifProv = context.watch<NotificationProvider>();

    return Scaffold(
      appBar: AppBar(
        title: const Text('Notifications'),
        actions: [
          if (notifProv.unreadCount > 0)
            TextButton(
              onPressed: () => notifProv.markAllRead(),
              child: const Text('Mark all read'),
            ),
        ],
      ),
      body: notifProv.notifications.isEmpty
          ? const Center(
              child: Column(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  Icon(Icons.notifications_none, size: 64, color: Colors.grey),
                  SizedBox(height: 16),
                  Text('No notifications', style: TextStyle(color: Colors.grey)),
                ],
              ),
            )
          : ListView.builder(
              itemCount: notifProv.notifications.length,
              itemBuilder: (context, index) {
                final n = notifProv.notifications[index];
                return ListTile(
                  leading: Icon(
                    _iconForType(n['type'] ?? ''),
                    color: n['is_read'] == true ? Colors.grey : Theme.of(context).colorScheme.primary,
                  ),
                  title: Text(
                    n['title'] ?? '',
                    style: TextStyle(
                      fontWeight: n['is_read'] == true ? FontWeight.normal : FontWeight.bold,
                    ),
                  ),
                  subtitle: Text(n['body'] ?? '', maxLines: 2, overflow: TextOverflow.ellipsis),
                  trailing: Text(
                    _timeAgo(n['created_at']?.toString() ?? ''),
                    style: const TextStyle(fontSize: 12, color: Colors.grey),
                  ),
                  onTap: () {
                    if (n['is_read'] == false) {
                      notifProv.markAsRead(n['id']);
                    }
                  },
                );
              },
            ),
    );
  }

  IconData _iconForType(String type) {
    switch (type) {
      case 'match_found':
        return Icons.compare_arrows;
      case 'announcement':
        return Icons.campaign;
      case 'event_invite':
        return Icons.event;
      case 'feedback':
        return Icons.rate_review;
      default:
        return Icons.notifications;
    }
  }

  String _timeAgo(String createdAt) {
    // Simplified time formatting
    if (createdAt.length >= 10) return createdAt.substring(0, 10);
    return createdAt;
  }
}

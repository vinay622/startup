import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../services/api_service.dart';

class ConnectionsScreen extends StatefulWidget {
  const ConnectionsScreen({super.key});

  @override
  State<ConnectionsScreen> createState() => _ConnectionsScreenState();
}

class _ConnectionsScreenState extends State<ConnectionsScreen> {
  List<Map<String, dynamic>> _connections = [];
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _fetchConnections();
  }

  Future<void> _fetchConnections() async {
    setState(() => _loading = true);
    try {
      final api = ApiService();
      final res = await api.get('/connections');
      setState(() {
        _connections = List<Map<String, dynamic>>.from(res['connections'] ?? []);
      });
    } catch (e) {
      // ignore
    } finally {
      setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Connections')),
      body: _loading
          ? const Center(child: CircularProgressIndicator())
          : _connections.isEmpty
              ? const Center(
                  child: Column(
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: [
                      Icon(Icons.people_outline, size: 64, color: Colors.grey),
                      SizedBox(height: 16),
                      Text('No connections yet', style: TextStyle(color: Colors.grey)),
                      SizedBox(height: 8),
                      Text('Complete exchanges to build connections'),
                    ],
                  ),
                )
              : RefreshIndicator(
                  onRefresh: _fetchConnections,
                  child: ListView.builder(
                    padding: const EdgeInsets.all(16),
                    itemCount: _connections.length,
                    itemBuilder: (context, index) {
                      final c = _connections[index];
                      final connectedUser = c['connected_user'] as Map<String, dynamic>? ?? {};
                      return Card(
                        margin: const EdgeInsets.only(bottom: 12),
                        child: ListTile(
                          leading: CircleAvatar(
                            backgroundColor: Theme.of(context).colorScheme.primaryContainer,
                            child: Text(
                              (connectedUser['name']?.toString() ?? '?').substring(0, 1).toUpperCase(),
                            ),
                          ),
                          title: Text(connectedUser['name'] ?? 'Unknown'),
                          subtitle: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              if (connectedUser['headline'] != null)
                                Text(connectedUser['headline'], style: const TextStyle(fontSize: 12)),
                              if (c['follow_up_commitment'] != null && c['follow_up_commitment'].toString().isNotEmpty)
                                Text('Follow-up: ${c['follow_up_commitment']}',
                                    style: const TextStyle(fontSize: 11, color: Colors.green)),
                            ],
                          ),
                          trailing: const Icon(Icons.arrow_forward_ios, size: 14),
                        ),
                      );
                    },
                  ),
                ),
    );
  }
}

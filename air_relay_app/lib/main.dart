// AirRelay Flutter Application
// Entry point for the Flutter UI layer

import 'package:flutter/material.dart';

void main() {
  runApp(const AirRelayApp());
}

class AirRelayApp extends StatelessWidget {
  const AirRelayApp({Key? key}) : super(key: key);

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'AirRelay',
      theme: ThemeData(
        primarySwatch: Colors.blue,
      ),
      home: const AirRelayHomePage(),
    );
  }
}

class AirRelayHomePage extends StatefulWidget {
  const AirRelayHomePage({Key? key}) : super(key: key);

  @override
  State<AirRelayHomePage> createState() => _AirRelayHomePageState();
}

class _AirRelayHomePageState extends State<AirRelayHomePage> {
  int _counter = 0;

  void _incrementCounter() {
    setState(() {
      _counter++;
    });
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('AirRelay'),
      ),
      body: const Center(
        child: Text(
          'Welcome to AirRelay File Transfer',
        ),
      ),
      floatingActionButton: FloatingActionButton(
        onPressed: () {},
        tooltip: 'Increment',
        child: const Icon(Icons.add),
      ),
    );
  }
}
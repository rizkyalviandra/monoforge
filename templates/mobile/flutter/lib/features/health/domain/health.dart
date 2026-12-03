import 'package:equatable/equatable.dart';

/// Whether the API can serve requests.
class Health extends Equatable {
  const new({required this.isUp});

  final bool isUp;

  @override
  List<Object> get props => [isUp];
}

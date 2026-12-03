import 'package:equatable/equatable.dart';

sealed class HealthState extends Equatable {
  const new();

  @override
  List<Object> get props => [];
}

final class HealthLoading extends HealthState {
  const new();
}

final class HealthUp extends HealthState {
  const new();
}

final class HealthDown extends HealthState {
  const new();
}

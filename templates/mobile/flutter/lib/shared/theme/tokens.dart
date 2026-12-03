import 'package:flutter/material.dart';

/// Design tokens: name by purpose, not by value.
abstract final class Tokens {
  static const space2 = 8.0;
  static const space4 = 16.0;
  static const radiusMd = 8.0;
  static const seed = Color(0xFF0B57D0);

  static ThemeData theme(Brightness brightness) => ThemeData(
    colorScheme: ColorScheme.fromSeed(seedColor: seed, brightness: brightness),
  );
}

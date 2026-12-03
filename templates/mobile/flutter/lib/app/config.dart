/// Build-time configuration, set with `--dart-define`.
abstract final class Config {
  /// A phone cannot reach your computer's "localhost": run with
  /// `--dart-define=API_URL=http://<your LAN IP>:8080`
  /// (Android emulator: http://10.0.2.2:8080).
  static const apiUrl = String.fromEnvironment(
    'API_URL',
    defaultValue: 'http://localhost:8080',
  );
}

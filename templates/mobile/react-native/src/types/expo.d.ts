// Expo CLI writes expo-env.d.ts on `expo start`, but it is gitignored, so a
// fresh checkout (or CI) would typecheck without Expo's globals. Keep the
// same reference here so `process.env` and friends are always typed.
/// <reference types="expo/types" />

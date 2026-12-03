import { messages, type MessageKey } from './messages';

/** Returns the user-facing text for a message key. */
export function t(key: MessageKey): string {
  return messages[key];
}

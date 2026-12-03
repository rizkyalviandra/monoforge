// User-facing strings, keyed by feature.screen.element(.state).
// Owned by the ux-writer; components must not hard-code text.
export const messages = {
  'app.intro': 'Your monorepo is running. Edit src/routes/+page.svelte to get started.',
  'health.title': 'API status',
  'health.status.loading': 'Checking the API…',
  'health.status.ok': 'The API is up.',
  'health.status.error': "We couldn't reach the API.",
  'health.retry': 'Try again',
} as const;

export type MessageKey = keyof typeof messages;

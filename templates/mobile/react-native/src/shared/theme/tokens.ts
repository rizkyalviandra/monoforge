// Design tokens: name by purpose, not by value.
export const tokens = {
  color: {
    bgCard: '#f5f5f5',
    textPrimary: '#1a1a1a',
    accent: '#0b57d0',
    onAccent: '#ffffff',
  },
  space: { 2: 8, 4: 16, 6: 24 },
  radius: { md: 8 },
  font: { body: 16, title: 20 },
} as const;

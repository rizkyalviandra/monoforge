import { Pressable, StyleSheet, Text, View } from 'react-native';

import { t } from '../../../shared/i18n/t';
import { tokens } from '../../../shared/theme/tokens';
import { useHealth } from '../api/useHealth';

export function HealthStatus() {
  const { isPending, isError, refetch } = useHealth();

  // The contract only allows status "ok", so a successful response means the API is up.
  let message = t('health.status.ok');
  if (isPending) {
    message = t('health.status.loading');
  } else if (isError) {
    message = t('health.status.error');
  }

  return (
    <View style={styles.card}>
      <Text style={styles.title} accessibilityRole="header">
        {t('health.title')}
      </Text>
      <Text style={styles.body} accessibilityLiveRegion="polite" testID="health-status">
        {message}
      </Text>
      {isError && (
        <Pressable
          accessibilityRole="button"
          onPress={() => void refetch()}
          style={({ pressed }) => [styles.button, pressed && styles.buttonPressed]}
        >
          <Text style={styles.buttonLabel}>{t('health.retry')}</Text>
        </Pressable>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  card: {
    padding: tokens.space[4],
    gap: tokens.space[2],
    borderRadius: tokens.radius.md,
    backgroundColor: tokens.color.bgCard,
  },
  title: { fontSize: tokens.font.title, fontWeight: '600', color: tokens.color.textPrimary },
  body: { fontSize: tokens.font.body, color: tokens.color.textPrimary },
  button: {
    minHeight: 44,
    paddingHorizontal: tokens.space[4],
    justifyContent: 'center',
    alignSelf: 'flex-start',
    borderRadius: tokens.radius.md,
    backgroundColor: tokens.color.accent,
  },
  buttonPressed: { opacity: 0.8 },
  buttonLabel: { fontSize: tokens.font.body, color: tokens.color.onAccent },
});

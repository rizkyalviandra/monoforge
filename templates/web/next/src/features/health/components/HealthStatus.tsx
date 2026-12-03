'use client';

import { t } from '../../../shared/i18n/t';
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
    <section className="card" aria-labelledby="health-title">
      <h2 id="health-title">{t('health.title')}</h2>
      <p role="status" aria-live="polite">
        {message}
      </p>
      {isError && (
        <button type="button" onClick={() => void refetch()}>
          {t('health.retry')}
        </button>
      )}
    </section>
  );
}

<script lang="ts">
  import { t } from '../../../shared/i18n/t';
  import { useHealth } from '../api/useHealth';

  const health = useHealth();

  // The contract only allows status "ok", so a successful response means the API is up.
  const message = $derived.by(() => {
    if (health.isPending) {
      return t('health.status.loading');
    }
    if (health.isError) {
      return t('health.status.error');
    }
    return t('health.status.ok');
  });
</script>

<section class="card" aria-labelledby="health-title">
  <h2 id="health-title">{t('health.title')}</h2>
  <p role="status" aria-live="polite">{message}</p>
  {#if health.isError}
    <button type="button" onclick={() => void health.refetch()}>
      {t('health.retry')}
    </button>
  {/if}
</section>

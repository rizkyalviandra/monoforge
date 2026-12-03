<script setup lang="ts">
import { computed } from 'vue';

import { t } from '../../../shared/i18n/t';
import { useHealth } from '../api/useHealth';

const { isPending, isError, refetch } = useHealth();

// The contract only allows status "ok", so a successful response means the API is up.
const message = computed(() => {
  if (isPending.value) {
    return t('health.status.loading');
  }
  if (isError.value) {
    return t('health.status.error');
  }
  return t('health.status.ok');
});
</script>

<template>
  <section class="card" aria-labelledby="health-title">
    <h2 id="health-title">{{ t('health.title') }}</h2>
    <p role="status" aria-live="polite">{{ message }}</p>
    <button v-if="isError" type="button" @click="() => void refetch()">
      {{ t('health.retry') }}
    </button>
  </section>
</template>

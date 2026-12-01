<template>
  <label class="mt-2 block text-xs text-gray-500">
    <span>{{ account.account_name }} · {{ t('accountOps.oauthLifecycle') }} <NewFeatureBadge v-if="userId != null" :notice-id="NEW_FEATURE_NOTICES.accountOpsOAuthLifecycle" :user-id="userId" /></span>
    <Select :model-value="account.oauth_lifecycle || 'temporary'" :options="lifecycleOptions" :disabled="busy || disabled" class="mt-1 w-full" size="sm" :aria-label="`${account.account_name} ${t('accountOps.oauthLifecycle')}`" data-testid="oauth-lifecycle" @update:model-value="save" />
    <span v-if="error" role="alert" class="block text-red-600">{{ error }}</span>
  </label>
</template>
<script setup lang="ts">
import { computed, ref, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import NewFeatureBadge from '@/components/common/NewFeatureBadge.vue'
import Select from '@/components/common/Select.vue'
import { NEW_FEATURE_NOTICES } from '@/constants/newFeatureNotices'
import { setAccountOpsOAuthLifecycle, type AccountOpsThresholdAccount, type AccountOpsOAuthLifecycle } from '@/api/admin/accountOps'
import { extractApiErrorMessage } from '@/utils/apiError'
const props = defineProps<{ account: AccountOpsThresholdAccount; disabled?: boolean; userId?: number | null }>()
const emit = defineEmits<{ updated: [] }>()
const { t } = useI18n()
const lifecycleOptions = computed(() => [
  { value: 'temporary', label: t('accountOps.oauthTemporary') },
  { value: 'long_term', label: t('accountOps.oauthLongTerm') }
])
const busy = ref(false), error = ref('')
let alive = true
onBeforeUnmount(() => { alive = false })
async function save(value: string) {
  if (busy.value || props.disabled || value === (props.account.oauth_lifecycle || 'temporary') || !['temporary', 'long_term'].includes(value)) return
  busy.value = true; error.value = ''
  try { await setAccountOpsOAuthLifecycle(props.account.account_id, value as AccountOpsOAuthLifecycle); if (alive) emit('updated') }
  catch (cause) { if (alive) error.value = extractApiErrorMessage(cause, t('accountOps.saveFailed')) }
  finally { if (alive) busy.value = false }
}
</script>

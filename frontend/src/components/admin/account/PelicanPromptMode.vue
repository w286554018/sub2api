<template>
  <div class="space-y-2" data-testid="pelican-prompt-mode">
    <div class="flex items-center gap-2">
      <label class="text-sm">{{ t('pelicanTests.questionBank.mode') }}
        <Select :model-value="modelValue || 'custom'" :options="modeOptions" :disabled="disabled" class="mt-1" data-testid="pelican-mode-select" :aria-label="t('pelicanTests.questionBank.mode')" @update:model-value="$event !== (modelValue || 'custom') && $emit('update:modelValue', $event)" />
      </label>
      <NewFeatureBadge :notice-id="NEW_FEATURE_NOTICES.pelicanRandomQuestionBank" :user-id="auth.user?.id" />
    </div>
    <p v-if="modelValue === 'random'" class="text-xs text-gray-500">{{ t('pelicanTests.questionBank.hint') }}</p>
  </div>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Select from '@/components/common/Select.vue'
import { useAuthStore } from '@/stores/auth'
import NewFeatureBadge from '@/components/common/NewFeatureBadge.vue'
import { NEW_FEATURE_NOTICES } from '@/constants/newFeatureNotices'
defineProps<{ modelValue?: 'custom' | 'random'; disabled?: boolean }>()
defineEmits<{ 'update:modelValue': [value: 'custom' | 'random'] }>()
const { t } = useI18n()
const modeOptions = computed(() => [
  { value: 'custom', label: t('pelicanTests.questionBank.custom') },
  { value: 'random', label: t('pelicanTests.questionBank.random') }
])
const auth = useAuthStore()
</script>

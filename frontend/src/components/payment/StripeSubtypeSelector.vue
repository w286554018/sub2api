<template>
  <label class="mt-4 block text-sm font-medium text-gray-700 dark:text-gray-300">
    {{ t('payment.stripePaymentMethod') }}
    <Select class="mt-2 w-full" :model-value="modelValue" :options="methodOptions" :aria-label="t('payment.stripePaymentMethod')" data-testid="stripe-subtype" @update:model-value="$event !== modelValue && emit('update:modelValue', $event)" />
  </label>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Select from '@/components/common/Select.vue'
import type { MethodFeeRates } from '@/types/payment'
import { paymentFeeRange } from './fees'

const props = defineProps<{ modelValue: string; methods: Record<string, MethodFeeRates>; feeWaived?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
const { t } = useI18n()
const methodOptions = computed(() => Object.entries(props.methods).map(([value, rates]) => ({
  value, label: `${t(`payment.methods.${value}`, value)} · ${props.feeWaived ? t('payment.fee') + ' 0%' : rateLabel(rates)}`
})))
function rateLabel(rates: MethodFeeRates): string {
  const { min, max } = paymentFeeRange(rates)
  return `${t('payment.fee')} ${min === max ? min : `${min}–${max}`}%`
}
</script>

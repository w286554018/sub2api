<template><div class="space-y-1"><QQRequiredSelect :model-value="modelValue || 0" :required="!!required" :options="templateOptions" :aria-label="t('coupon.template')" data-testid="qq-coupon-template" @update:model-value="emit('update:modelValue', Number($event))" /><p v-if="error" role="alert" class="text-xs text-red-600">{{ error }}</p><RouterLink to="/admin/orders/coupons" class="text-xs text-primary-600">{{ t('coupon.adminTitle') }}</RouterLink></div></template>
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminCouponAPI, type CouponTemplate } from '@/api/coupons'
import QQRequiredSelect from './QQRequiredSelect.vue'
const props = defineProps<{ modelValue?: number; required?: boolean }>()
const emit = defineEmits<{ 'update:modelValue': [value: number] }>()
const { t } = useI18n(), items = ref<CouponTemplate[]>([]), error = ref('')
const templateOptions = computed(() => [
  { value: 0, label: t(props.required ? 'qqbot.rewardEditor.selectCoupon' : 'coupon.noTemplate') },
  ...(props.modelValue && !items.value.some(item => item.id === props.modelValue)
    ? [{ value: props.modelValue, label: t('coupon.unavailableTemplate', { id: props.modelValue }), disabled: true }] : []),
  ...items.value.map(item => ({ value: item.id, label: `#${item.id} ${item.name} · ${item.currency}` })),
])
onMounted(async () => { try { items.value = (await adminCouponAPI.templates()).data.filter(c => c.enabled) } catch (e) { error.value = (e as Error).message } })
</script>

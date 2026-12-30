<template>
  <button
    type="button"
    data-testid="fast-badge"
    class="inline-flex shrink-0 items-center gap-0.5 whitespace-nowrap rounded-full px-1.5 py-0.5 text-[11px] font-medium leading-4 ring-1 ring-inset focus-visible:outline-2 focus-visible:outline-primary-500"
    :class="waived ? 'bg-emerald-50 text-emerald-800 ring-emerald-200/70 dark:bg-emerald-500/15 dark:text-emerald-300 dark:ring-emerald-400/25' : 'bg-primary-50 text-primary-700 ring-primary-200/70 dark:bg-primary-500/15 dark:text-primary-300 dark:ring-primary-400/25'"
    :aria-label="waived ? t('usage.fastWaivedTitle') : t('usage.fastTitle')"
    @mouseenter="showFast($event)"
    @mouseleave="!isMobile && scheduleHide()"
    @focus="showFast($event)"
    @blur="!isMobile && hideFast()"
    @keydown.esc="hideFast"
    @click.stop="showFast($event)"
  >
    <Icon name="bolt" size="xs" class="fill-amber-400 text-amber-500 dark:text-amber-300" aria-hidden="true" />
    {{ waived ? t('usage.fastWaived') : 'Fast' }}
  </button>
  <UsageDetailPopover v-if="fastAnchor" :show="true" :anchor="fastAnchor"
    :title="waived ? t('usage.fastWaivedTitle') : t('usage.fastTitle')"
    @close="hideFast" @mouseenter="cancelHide" @mouseleave="scheduleHide()">
    <div class="w-72 max-w-full space-y-2 whitespace-normal rounded-xl border border-gray-700 bg-gray-900 p-3 text-xs leading-5 text-gray-100 shadow-xl dark:border-gray-600 dark:bg-gray-800">
      <div v-if="!isMobile" class="flex items-center gap-1 font-semibold text-white">
        <Icon name="bolt" size="sm" class="fill-amber-400 text-amber-400" />
        {{ waived ? t('usage.fastWaivedTitle') : t('usage.fastTitle') }}
      </div>
      <p>{{ fastExplanation }}</p>
      <div class="flex items-center justify-between border-t border-white/10 pt-2 text-gray-300">
        <span>{{ t('usage.fastSurcharge') }}</span>
        <span v-if="waived" class="flex items-center gap-2 text-emerald-300">
          <s v-if="waivedFastRate" class="text-gray-400">{{ waivedFastRate }}×</s>{{ t('usage.fastWaived') }}
        </span>
        <span v-else class="text-primary-300">{{ unknown ? '—' : t('usage.fastModelRate') }}</span>
      </div>
    </div>
  </UsageDetailPopover>
</template>

<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import type { UsageLog } from '@/types'
import { customerCostSnapshot, customerCostsUnknown } from '@/utils/customerCostDetails'
import UsageDetailPopover from './UsageDetailPopover.vue'

const props = defineProps<{ row: UsageLog }>()
const { t } = useI18n()
const detail = computed(() => customerCostSnapshot(props.row))
const waived = computed(() => detail.value?.free_fast === true)
const unknown = computed(() => customerCostsUnknown(props.row))
const fastExplanation = computed(() => {
  if (waived.value) return t('usage.fastWaivedInfo')
  return t(unknown.value ? 'usage.fastUnknownInfo' : 'usage.fastPaidInfo')
})

// 只在本次输入、输出的实际价与标准价支持同一倍率时显示，避免混入分组折扣和缓存费用。
const waivedFastRate = computed(() => {
  const row = props.row
  const snapshot = detail.value
  if (!snapshot?.free_fast) return null
  const rates = (['input_cost', 'output_cost'] as const)
    .filter(key => snapshot[key] > 0)
    .map(key => row[key] / snapshot[key])
  const rate = rates[0]
  if (!Number.isFinite(rate) || rate <= 1 || !rates.every(value => Math.abs(value - rate) < 0.001)) return null
  return Number(rate.toFixed(3))
})

const fastAnchor = ref<DOMRect | null>(null)
const isMobile = ref(false)
let hideTimer: ReturnType<typeof setTimeout> | undefined
const cancelHide = () => clearTimeout(hideTimer)
function hideFast() {
  cancelHide()
  fastAnchor.value = null
}
function scheduleHide() {
  cancelHide()
  hideTimer = setTimeout(hideFast, 120)
}
function showFast(event: Event) {
  isMobile.value = window.innerWidth < 768
  if (isMobile.value && event.type !== 'click') return
  cancelHide()
  fastAnchor.value = (event.currentTarget as HTMLElement).getBoundingClientRect()
}
onUnmounted(cancelHide)
</script>

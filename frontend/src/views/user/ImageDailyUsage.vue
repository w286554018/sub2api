<template>
  <section class="daily rounded-xl border border-[#ebedf0] bg-[#f7f8fa] dark:border-white/[0.08] dark:bg-white/[0.04]" aria-label="每日生图统计">
    <div class="flex flex-wrap items-center gap-x-5 gap-y-2 px-4 py-3 text-sm text-[#64748b] dark:text-[#94a3b8]" aria-live="polite">
      <template v-if="days.length">
        <span>今日生图 <strong class="text-base font-semibold tabular-nums text-[#1f2329] dark:text-[#f1f5f9]">{{ days[0].images }}</strong> 张</span>
        <span>近 7 天 <b class="font-semibold tabular-nums text-[#1f2329] dark:text-[#f1f5f9]">{{ week }}</b> 张</span>
        <span v-if="hasSite">全站今日 <b class="font-semibold tabular-nums text-[#1f2329] dark:text-[#f1f5f9]">{{ days[0].site }}</b> 张</span>
      </template>
      <span v-if="failed" role="alert">{{ days.length ? '更新失败，显示上次统计' : '统计加载失败' }}</span>
      <span v-else-if="!days.length">正在读取生图统计…</span>
      <div class="ml-auto flex items-center gap-3 text-xs font-medium text-[#1677ff] dark:text-[#60a5fa]">
        <button type="button" class="transition-opacity hover:opacity-70" :disabled="loading" aria-label="刷新生图统计" @click="load">{{ loading ? '更新中…' : '刷新' }}</button>
        <button v-if="days.length" type="button" class="transition-opacity hover:opacity-70" :aria-expanded="expanded" aria-controls="daily-images" @click="expanded = !expanded">
          {{ expanded ? '收起明细 ↑' : '近 30 天明细 ↓' }}
        </button>
      </div>
    </div>
    <div v-if="days.length" v-show="expanded" id="daily-images" class="px-4 pb-3">
      <p class="mb-2 text-xs text-[#64748b] dark:text-[#94a3b8]">按北京时间统计画布和 API 记录的出图张数，含改图。</p>
      <div class="max-h-60 overflow-y-auto rounded-xl border border-[#ebedf0] bg-white dark:border-white/[0.08] dark:bg-[#181b22]">
        <table class="w-full text-left text-sm tabular-nums">
          <thead class="sticky top-0 bg-[#f7f8fa] text-xs font-medium text-[#64748b] dark:bg-[#1f232c] dark:text-[#94a3b8]"><tr><th>日期</th><th>我的生图</th><th v-if="hasSite">全站生图</th></tr></thead>
          <tbody><tr v-for="day in days" :key="day.date" class="border-t border-[#f0f2f5] dark:border-white/[0.06]">
            <td>{{ day.date }}</td><td>{{ day.images }} 张</td><td v-if="hasSite">{{ day.site }} 张</td>
          </tr></tbody>
        </table>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import apiClient from '@/api/client'

type ImageDay = { date: string; images: number; site?: number }
const props = defineProps<{ busy: boolean }>()
const days = ref<ImageDay[]>([])
const week = computed(() => days.value.slice(0, 7).reduce((sum, day) => sum + day.images, 0))
const hasSite = computed(() => days.value[0]?.site != null)
const expanded = ref(false)
const failed = ref(false)
const loading = ref(false)
let controller: AbortController | undefined
let timer: number

async function load() {
  controller?.abort()
  controller = new AbortController()
  const { signal } = controller
  loading.value = true
  failed.value = false
  try {
    const { data } = await apiClient.get<ImageDay[]>('/usage/site-summary', { params: { view: 'images' }, signal })
    if (!Array.isArray(data) || data.length !== 30 || !data.every(day => Number.isInteger(day.images) && day.date)) {
      throw new Error('Invalid image report')
    }
    if (!signal.aborted) days.value = data
  } catch {
    if (!signal.aborted) failed.value = true
  } finally {
    if (!signal.aborted) loading.value = false
  }
}

// 网关异步写入用量，整批结束后稍等再读，也覆盖中途失败但已出图的情况。
watch(() => props.busy, busy => {
  window.clearTimeout(timer)
  if (!busy) timer = window.setTimeout(load, 1500)
})
function refreshOnReturn() {
  if (!document.hidden) void load()
}
let midnight: number
function scheduleMidnight() {
  const day = 86400000
  const elapsed = (Date.now() + 8 * 3600000) % day
  midnight = window.setTimeout(() => {
    refreshOnReturn()
    scheduleMidnight()
  }, day - elapsed + 1000)
}
onMounted(() => {
  void load()
  scheduleMidnight()
  document.addEventListener('visibilitychange', refreshOnReturn)
})
onBeforeUnmount(() => {
  controller?.abort()
  window.clearTimeout(timer)
  window.clearTimeout(midnight)
  document.removeEventListener('visibilitychange', refreshOnReturn)
})
</script>

<style scoped>
th, td { padding: .45rem .75rem; }
</style>

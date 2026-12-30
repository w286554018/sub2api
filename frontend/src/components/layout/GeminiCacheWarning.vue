<template>
  <section v-for="item in warnings" :key="item.id" class="cache-warning" role="status">
    <strong>{{ item.model }} · 连续 3 次缓存命中率低于 20%</strong>
    <p>{{ item.summary }}更多输入可能按普通输入价格计费。</p>
    <div class="actions">
      <span>{{ item.time }}（北京时间）</span>
      <button type="button" @click="copyToClipboard(item.report, '已复制排查信息')">复制排查信息</button>
    </div>
    <ul><li v-for="tip in item.tips" :key="tip">{{ tip }}</li></ul>
    <details><summary>查看排查记录</summary><pre>{{ item.report }}</pre></details>
  </section>
</template>

<script setup lang="ts">
import { ref, watch, onMounted, onUnmounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { usageAPI } from '@/api/usage'
import { useClipboard } from '@/composables/useClipboard'
import { cacheWarnings } from '@/utils/geminiCache'

const auth = useAuthStore()
const { copyToClipboard } = useClipboard()
const warnings = ref<ReturnType<typeof cacheWarnings>>([])
let pending: AbortController | undefined
let timer: number

async function refresh() {
  const owner = auth.user?.id
  if (!owner || document.hidden || pending) return
  const request = new AbortController()
  pending = request
  try {
    const result = await usageAPI.query({ page: 1, page_size: 100, sort_by: 'created_at', sort_order: 'desc' }, { signal: request.signal })
    if (!request.signal.aborted && owner === auth.user?.id) {
      warnings.value = cacheWarnings(result.items.filter(row => row.user_id === owner))
    }
  } catch {
    if (!request.signal.aborted) warnings.value = []
  } finally {
    if (pending === request) pending = undefined
  }
}

watch(() => auth.user?.id, () => {
  pending?.abort()
  pending = undefined
  warnings.value = []
  void refresh()
})
onMounted(() => {
  void refresh()
  timer = window.setInterval(refresh, 60000)
  document.addEventListener('visibilitychange', refresh)
})
onUnmounted(() => {
  pending?.abort()
  window.clearInterval(timer)
  document.removeEventListener('visibilitychange', refresh)
})
</script>

<style scoped>
.cache-warning { margin-bottom: 1rem; padding: 1rem 1.25rem; border: 1px solid #e8af61; border-radius: 14px; background: #fff8ed; color: #783609; font-size: 14px; line-height: 1.65; overflow-wrap: anywhere; }
strong { font-size: 16px; }
.actions { display: flex; flex-wrap: wrap; gap: 0.5rem 1rem; align-items: center; margin: 0.4rem 0; font-size: 13px; }
button { border: 1px solid currentColor; border-radius: 8px; padding: 3px 10px; font-weight: 600; }
ul { padding-left: 1.2rem; list-style: disc; }
summary { cursor: pointer; margin-top: 0.4rem; }
pre { white-space: pre-wrap; font-size: 12px; user-select: text; }
:global(.dark) .cache-warning { background: #392816; color: #ffdbab; border-color: #a36a31; }
</style>

<script setup lang="ts">
import { computed, ref } from 'vue'
import Icon from '@/components/icons/Icon.vue'
import type { MonitorSample, MonitorV3StatusPage } from '@/api/channelMonitorV3'
import { HISTORY_HOURS, probeTimeline } from './probeTimeline'

const props = defineProps<{ status: MonitorV3StatusPage; loading: boolean }>()
defineEmits<{ (event: 'refresh'): void }>()
const selected = ref<{ id: number; slot: number }>()
const rows = computed(() => props.status.categories.flatMap(group => group.components.map(item => ({
  id: item.id, group: group.name, name: item.name,
  ...probeTimeline(item.samples || [], Date.parse(props.status.generated_at), props.status.interval_minutes)
}))))
const available = computed(() => rows.value.filter(row => !row.stale && !row.active).length)
const incidents = computed(() => rows.value.flatMap(row => row.outages.map(event => ({ ...event, name: row.name })))
  .sort((a, b) => Date.parse(b.first) - Date.parse(a.first)))
function clock(value: string | number) {
  const date = new Date(new Date(value).getTime() + 8 * 3600000)
  return date.toISOString().slice(5, 19).replace('T', ' ')
}
function time(value: string) {
  return clock(value).slice(6)
}
function moveFocus(event: KeyboardEvent, index: number, count: number) {
  const offsets: Record<string, number> = { ArrowLeft: -1, ArrowRight: 1 }
  const offset = offsets[event.key]
  if (!offset) return
  event.preventDefault()
  const next = Math.min(count - 1, Math.max(0, index + offset))
  const grid = (event.currentTarget as HTMLButtonElement).parentElement
  grid?.querySelectorAll('button')[next]?.focus()
}
function detail(cell: { slot: number; sample?: MonitorSample }) {
  const sample = cell.sample
  if (!sample) return clock(cell.slot) + ' · 无记录'
  if (sample.outcome === 'running') return clock(sample.at) + ' · ' + (Date.parse(props.status.generated_at) - Date.parse(sample.at) < 180000 ? '检测中' : '未完成')
  return clock(sample.at) + ' · ' + (sample.outcome === 'success' ? '成功' : '失败') + ' · ' + sample.latency_ms + ' ms'
}
</script>

<template>
  <section class="overview text-gray-900 dark:text-gray-100" aria-label="模型可用性">
    <header class="flex items-center justify-between gap-2">
      <div>
        <div class="flex flex-wrap items-center gap-x-3">
          <h2 class="text-lg font-semibold">模型可用性</h2>
          <span class="text-sm font-medium tabular-nums" :class="available === rows.length ? 'text-emerald-700 dark:text-emerald-400' : 'text-gray-600 dark:text-gray-300'">{{ available }} / {{ rows.length }} 可用</span>
        </div>
        <p class="muted text-xs">每 {{ status.interval_minutes }} 分钟检测 · 北京时间 {{ time(status.generated_at) }}</p>
      </div>
      <button class="btn btn-secondary shrink-0 gap-1.5" :disabled="loading" @click="$emit('refresh')">
        <Icon name="refresh" size="sm" :class="{ 'animate-spin': loading }" />刷新
      </button>
    </header>
    <div class="card mt-3 tabular-nums">
      <div class="line headings muted rounded-t-xl bg-gray-50 text-xs dark:bg-dark-800">
        <span>分组</span><span>模型</span><span>当前状态</span><span class="text-right">平均耗时</span>
        <span class="text-right">可用率</span><span class="flex justify-between"><span>{{ HISTORY_HOURS }} 小时前</span><span>现在</span></span><span class="text-right">最近检测</span>
      </div>
      <article v-for="(row, index) in rows" :key="row.id" class="line model border-gray-100 dark:border-dark-700"
        :class="index && rows[index - 1].group !== row.group ? 'border-t-2' : 'border-t'">
        <span class="group-name w-fit rounded px-1.5 py-0.5 text-xs font-medium capitalize" :class="row.group.toLowerCase() === 'gemini' ? 'bg-indigo-50 text-indigo-700 dark:bg-indigo-900/40 dark:text-indigo-300' : 'bg-teal-50 text-teal-700 dark:bg-teal-900/40 dark:text-teal-300'">{{ row.group }}</span>
        <h3 class="model-name font-semibold">{{ row.name }}</h3>
        <span class="state inline-flex items-center gap-1.5 text-xs font-medium" :class="row.stale ? 'muted' : row.active ? 'text-red-600 dark:text-red-400' : 'text-emerald-700 dark:text-emerald-400'">
          <i class="h-2 w-2 rounded-full bg-current"></i>{{ row.stale ? (row.pending ? '检测中' : '待确认') : row.active ? '不可用' : '可用' }}
        </span>
        <span class="latency text-right" :title="'近 ' + HISTORY_HOURS + ' 小时平均耗时'">{{ row.average === null ? '—' : row.average + ' ms' }}</span>
        <span class="rate text-right font-semibold" :title="'近 ' + HISTORY_HOURS + ' 小时可用率'" :class="{ 'text-red-600 dark:text-red-400': row.rate !== null && row.rate < 60 }">{{ row.rate === null ? '—' : row.rate + '%' }}</span>
        <div class="history relative min-w-0"
          @mouseleave="selected = undefined" @focusout="selected = undefined" @keydown.esc="selected = undefined">
          <button v-for="(cell, i) in row.cells" :key="cell.slot" class="sample" :tabindex="i === row.cells.length - 1 ? 0 : -1"
            @keydown="moveFocus($event, i, row.cells.length)" :aria-label="row.name + ' · ' + detail(cell)"
            @mouseenter="selected = { id: row.id, slot: cell.slot }" @focus="selected = { id: row.id, slot: cell.slot }" @click="selected = { id: row.id, slot: cell.slot }">
            <span class="block h-full w-full" :class="cell.sample?.outcome === 'success' ? 'bg-emerald-500' : cell.sample?.outcome === 'failure' ? 'bg-red-500' : cell.sample && row.pending && cell === row.cells[row.cells.length - 1] ? 'animate-pulse bg-sky-400' : 'bg-gray-200 dark:bg-dark-600'"></span>
            <span v-if="selected?.id === row.id && selected.slot === cell.slot" class="tip absolute bottom-full z-10 rounded bg-gray-900 px-2 py-1 text-xs text-white shadow-md" role="tooltip">{{ detail(cell) }}</span>
          </button>
        </div>
        <time class="checked muted text-right text-xs" :title="row.latest && clock(row.latest.at)">{{ row.pending ? '检测中' : row.latest ? time(row.latest.at) : '待检测' }}</time>
        <p v-if="row.active && !row.stale" class="outage text-xs text-red-600 dark:text-red-400">
          首次失败 {{ clock(row.active.first) }} · 上次成功 {{ row.lastSuccess ? clock(row.lastSuccess.at) : '暂无记录' }}
        </p>
      </article>
    </div>
    <div class="legend muted my-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs">
      <span><i class="bg-emerald-500"></i>成功</span><span><i class="bg-red-500"></i>失败</span><span><i class="bg-gray-200 dark:bg-dark-600"></i>无记录</span>
      <span>近 {{ HISTORY_HOURS }} 小时 · 每条 {{ status.interval_minutes }} 分钟 · 平均耗时仅计成功请求</span>
    </div>
    <details class="card">
      <summary class="cursor-pointer px-4 py-3 text-sm font-medium">近 7 天异常记录 <span class="muted ml-1">{{ incidents.length }} 次</span></summary>
      <p v-if="!incidents.length" class="muted px-4 pb-4 text-sm">暂无检测失败记录</p>
      <div v-for="item in incidents" :key="item.name + item.first" class="incident grid gap-x-4 gap-y-1 border-t border-gray-100 px-4 py-3 text-xs tabular-nums dark:border-dark-700">
        <strong>{{ item.name }}</strong>
        <span><span class="muted">首次失败</span>{{ clock(item.first) }}</span>
        <span><span class="muted">最后失败</span>{{ clock(item.last) }}</span>
        <span><span class="muted">恢复时间</span>{{ item.recovered ? clock(item.recovered) : item.interrupted ? '检测中断' : '尚未恢复' }}</span>
      </div>
    </details>
  </section>
</template>

<style scoped>
.overview { container-type: inline-size; }
.muted { @apply text-gray-500 dark:text-gray-400; }
.line {
  display: grid;
  grid-template-columns: 58px minmax(218px, .75fr) 56px 72px 50px minmax(224px, 1.5fr) 62px;
  align-items: center;
  column-gap: clamp(10px, 1.5cqw, 28px);
  padding-inline: clamp(12px, 1.6cqw, 24px);
}
.headings { min-height: 36px; }
.model { min-height: clamp(44px, calc((100dvh - 320px) / 8), 66px); font-size: 14px; }
.model-name, .incident { overflow-wrap: anywhere; }
.outage { grid-column: 2 / -1; padding-bottom: 6px; }
.history {
  display: grid;
  grid-auto-flow: column;
  grid-auto-columns: minmax(0, 1fr);
  height: 32px;
  align-items: center;
}
.history .sample {
  min-width: 0;
  min-height: 0;
  height: 100%;
  padding: 3px min(1px, 12%);
}
.sample > span:first-child { border-radius: 2px; }
.sample:hover > span:first-child, .sample:focus-visible > span:first-child { transform: scaleY(1.17); filter: brightness(.84); }
.tip { pointer-events: none; right: 0; width: max-content; max-width: min(75cqw, 260px); }
.legend span { display: inline-flex; align-items: center; gap: 5px; }
.legend i { width: 8px; height: 8px; border-radius: 2px; }
.incident { grid-template-columns: 1.4fr repeat(3, 1fr); align-items: center; }
.incident > span { display: flex; flex-wrap: wrap; column-gap: 8px; }
@container (min-width: 840px) and (max-width: 960px) {
  .model { font-size: 13px; }
}
@container (max-width: 839px) {
  .headings { display: none; }
  .model {
    grid-template-columns: 54px minmax(0, 1fr) 66px 54px;
    grid-template-areas: 'group name name state' 'checked history latency rate';
    padding: 5px 12px;
    gap: 2px 10px;
    font-size: 13px;
  }
  .group-name { grid-area: group; }
  .model-name { grid-area: name; }
  .state { grid-area: state; justify-self: end; }
  .checked { grid-area: checked; text-align: left; }
  .history { grid-area: history; height: 26px; }
  .latency { grid-area: latency; }
  .rate { grid-area: rate; }
  .outage { grid-column: 1 / -1; padding: 0; }
  .history .sample { padding-block: 2px; }
  .tip { left: 50%; right: auto; transform: translateX(-50%); max-width: 65cqw; }
  .incident { grid-template-columns: 1fr; }
  .incident > span { justify-content: space-between; }
}
@container (max-width: 510px) {
  .model { grid-template-areas: 'checked name name state' 'history history latency rate'; }
  .group-name { display: none; }
  .tip { left: 0; transform: none; max-width: 77cqw; }
}
@container (max-width: 410px) {
  .model {
    grid-template-columns: 48px minmax(0, 1fr) 58px 48px;
    padding: 4px 9px;
    font-size: 12px;
    column-gap: 6px;
  }
  .group-name { padding: 1px 3px; font-size: 11px; }
  .history { height: 22px; }
  .history .sample { padding-inline: .5px; }
}
@media (max-height: 720px) {
  @container (max-width: 839px) {
    .model { min-height: 0; padding-block: 2px; row-gap: 0; }
    .history { height: 19px; }
    .legend { margin-block: 4px; }
    summary { padding-block: 8px; }
  }
}
</style>

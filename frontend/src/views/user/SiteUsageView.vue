<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import apiClient from '@/api/client'

const columns = {
  claude: 'Claude', codex: 'Codex', gemini: 'Gemini', total: '总消耗', requests: '请求数', images: '生图张数'
}
type Metric = keyof typeof columns
type Row = Record<Metric, number> & { name: string }
const groups = { all: '全部分组', default: '默认分组', vip: 'VIP 分组' }
type Group = keyof typeof groups
type Report = { group: Group; can_switch: boolean; rows: Row[] }
const group = ref<Group>()
const canSwitch = ref(false)
const groupLabel = computed(() => group.value ? groups[group.value] : '')
function selectGroup(value: Group) {
  group.value = value
  void load()
}
const keys = Object.keys(columns) as Metric[]
const amountKeys = keys.filter(key => key !== 'requests' && key !== 'images')
const periods = ['本日', '本周', '本月', '自定义'] as const
type Period = typeof periods[number]
const period = ref<Period>('本日')
const start = ref('')
const end = ref('')
const rows = ref<Row[]>([])
const loading = ref(false)
const error = ref('')
const exportError = ref('')
const sort = ref<Metric>('total')
const descending = ref(true)
const ordered = computed(() => [...rows.value].sort((a, b) =>
  (a[sort.value] - b[sort.value]) * (descending.value ? -1 : 1)))
const totals = computed(() => {
  const sum: Row = { name: '合计', claude: 0, codex: 0, gemini: 0, total: 0, requests: 0, images: 0 }
  for (const row of rows.value) {
    for (const key of keys) sum[key] += row[key]
  }
  return sum
})
const range = computed(() => start.value + ' 至 ' + end.value + '（北京时间）')
const money = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD', useGrouping: false, minimumFractionDigits: 2, maximumFractionDigits: 2 })
function format(row: Row, key: Metric) {
  return key === 'requests' || key === 'images' ? String(row[key]) : money.format(row[key])
}
function orderBy(key: Metric) {
  descending.value = sort.value === key ? !descending.value : true
  sort.value = key
}
function choose(value: Period) {
  period.value = value
  if (value !== '自定义') {
    const date = new Date(Date.now() + 8 * 3600000)
    end.value = date.toISOString().slice(0, 10)
    if (value === '本周') date.setUTCDate(date.getUTCDate() - (date.getUTCDay() + 6) % 7)
    if (value === '本月') date.setUTCDate(1)
    start.value = date.toISOString().slice(0, 10)
  }
  void load()
}
let request = 0
async function load() {
  const current = ++request
  rows.value = []
  exportError.value = ''
  loading.value = false
  if (!start.value || !end.value || start.value > end.value || Date.parse(end.value) - Date.parse(start.value) >= 366 * 86400000) {
    error.value = '请选择有效的起止日期，范围最多 366 天。'
    return
  }
  error.value = ''
  loading.value = true
  try {
    const { data } = await apiClient.get<Report>('/usage/site-summary', {
      params: { start: start.value, end: end.value, group: canSwitch.value ? group.value : 'auto' }
    })
    if (request !== current) return
    if (!Array.isArray(data.rows) || data.rows.some(row => !Number.isInteger(row.images))) throw new Error('Invalid report')
    group.value = data.group
    canSwitch.value = data.can_switch
    rows.value = data.rows.filter(row => row.total !== 0 || row.images > 0 || row.requests > 0)
  } catch {
    if (request !== current) return
    group.value = undefined
    canSwitch.value = false
    error.value = '加载用量失败，请刷新重试。'
  } finally {
    if (request === current) loading.value = false
  }
}
async function exportExcel() {
  const filename = '用量统计_' + groupLabel.value + '_' + start.value + '_' + end.value + '.xlsx'
  const data = [
    ['用量统计（美元）', range.value, groupLabel.value],
    ['序号', '用户名', ...Object.values(columns)],
    ...ordered.value.map((row, i) => [i + 1, row.name, ...keys.map(key => row[key])]),
    ['', '合计', ...keys.map(key => totals.value[key])]
  ]
  try {
    const xlsx = await import('xlsx')
    const workbook = xlsx.utils.book_new()
    const sheet = xlsx.utils.aoa_to_sheet(data)
    // 保留数值类型及原始精度，Excel 显示与页面、打印版一致。
    const widths = keys.map((key, col) => {
      const count = key === 'requests' || key === 'images'
      let width = count ? 12 : 15
      for (let row = 2; row < data.length; row++) {
        const cell = sheet[xlsx.utils.encode_cell({ r: row, c: col + 2 })]
        cell.z = count ? '0' : '0.00'
        width = Math.max(width, Number(cell.v).toFixed(count ? 0 : 2).length + 3)
      }
      return width
    })
    sheet['!cols'] = [9, 40, ...widths].map(wch => ({ wch }))
    xlsx.utils.book_append_sheet(workbook, sheet, '用量统计')
    xlsx.writeFile(workbook, filename)
  } catch {
    exportError.value = 'Excel 导出失败，请重试。'
  }
}
function printReport() {
  window.print()
}
onMounted(() => choose('本日'))
</script>

<template>
  <AppLayout>
    <section class="site-report space-y-5 text-gray-900 dark:text-gray-100">
      <div class="controls flex flex-wrap items-center justify-between gap-3">
        <div class="flex max-w-full gap-3 overflow-x-auto whitespace-nowrap">
          <div v-if="canSwitch" class="segmented-control flex shrink-0" role="group" aria-label="用户分组">
            <button v-for="(label, value) in groups" :key="value" :aria-pressed="group === value"
              class="rounded-lg px-2 py-2 text-sm font-medium sm:px-5"
              @click="selectGroup(value)">{{ label }}</button>
          </div>
          <div class="segmented-control flex shrink-0" role="group" aria-label="统计周期">
            <button v-for="item in periods" :key="item" :aria-pressed="period === item"
              class="rounded-lg px-2 py-2 text-sm font-medium sm:px-5"
              @click="choose(item)">{{ item }}</button>
          </div>
        </div>
        <div class="flex flex-wrap gap-2">
          <button class="btn btn-secondary" @click="choose(period)">刷新</button>
          <button class="btn btn-secondary" :disabled="!rows.length" @click="printReport">导出 PDF</button>
          <button class="btn btn-primary" :disabled="!rows.length" @click="exportExcel">导出 Excel</button>
        </div>
      </div>
      <div v-if="period === '自定义'" class="controls flex flex-wrap items-center gap-2">
        <input v-model="start" class="input w-auto" aria-label="开始日期" type="date" @change="load" />
        至 <input v-model="end" class="input w-auto" aria-label="结束日期" type="date" @change="load" />
      </div>
      <h1 class="hidden text-xl font-bold print:block">用量统计</h1>
      <p class="text-xs font-medium text-[#64748b] dark:text-[#94a3b8]"><strong v-if="groupLabel" class="font-semibold text-[#1f2329] dark:text-[#f1f5f9]">{{ groupLabel }} · </strong>{{ range }} · 实际消耗（美元）</p>
      <p v-if="exportError" role="alert">{{ exportError }}</p>
      <p v-if="error" role="alert" class="card p-6 text-red-500">{{ error }}</p>
      <p v-else-if="loading" class="card p-6" role="status">正在加载用量…</p>
      <template v-else>
        <div class="summary grid grid-cols-2 gap-3">
          <div v-for="key in amountKeys" :key="key" class="card p-4" :class="key === 'total' && 'border-[#bfdbfe] bg-[#f8fbff] dark:border-[#1677ff]/35 dark:bg-[#1677ff]/[0.08]'">
            <div class="mb-1.5 text-xs font-medium text-[#64748b] dark:text-[#94a3b8]">{{ columns[key] }}</div>
            <strong class="block whitespace-nowrap font-semibold tabular-nums" :class="key === 'total' ? 'text-[#1677ff] dark:text-[#60a5fa]' : 'text-[#1f2329] dark:text-[#f1f5f9]'">{{ format(totals, key) }}</strong>
          </div>
        </div>
        <div class="card overflow-x-auto">
          <table class="w-full text-sm tabular-nums">
            <thead class="bg-[#f7f8fa] text-xs font-medium text-[#64748b] dark:bg-[#1f232c] dark:text-[#94a3b8]"><tr>
              <th>序号</th><th>用户名</th>
              <th v-for="key in keys" :key="key" :aria-sort="sort === key ? (descending ? 'descending' : 'ascending') : 'none'">
                <button @click="orderBy(key)">{{ columns[key] }} <span class="controls">{{ sort === key ? (descending ? '↓' : '↑') : '↕' }}</span></button>
              </th>
            </tr></thead>
            <tbody>
              <tr v-for="(row, i) in ordered" :key="i" class="border-t border-[#f0f2f5] transition-colors hover:bg-[#f7f9fc] dark:border-white/[0.06] dark:hover:bg-white/[0.025]">
                <td class="text-[#94a3b8]">{{ i + 1 }}</td><td class="username font-medium text-[#1f2329] dark:text-[#f1f5f9]">{{ row.name }}</td>
                <td v-for="key in keys" :key="key" :class="key === 'total' && 'font-semibold text-[#1677ff] dark:text-[#60a5fa]'">{{ format(row, key) }}</td>
              </tr>
              <tr v-if="!rows.length"><td :colspan="keys.length + 2">所选时间范围内暂无消耗</td></tr>
              <tr class="border-t border-[#ebedf0] font-semibold text-[#1f2329] dark:border-white/[0.10] dark:text-[#f1f5f9]"><td colspan="2">合计 · {{ rows.length }} 人</td>
                <td v-for="key in keys" :key="key">{{ format(totals, key) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
    </section>
  </AppLayout>
</template>

<style scoped>
.site-report { container-type: inline-size; }
table { min-width: 52rem; }
th, td { padding: 0.875rem 0.75rem; text-align: right; white-space: nowrap; }
th:first-child, td:first-child, th:nth-child(2), .username { text-align: left; }
th:first-child { width: 6%; }
th:nth-child(2) { width: 24%; }
.username { white-space: normal; overflow-wrap: anywhere; }
.summary { overflow-x: auto; grid-template-columns: repeat(2, minmax(max-content, 1fr)); }
.summary strong { font-size: clamp(0.875rem, 2.2cqi, 1.25rem); }
@container (min-width: 48rem) {
  .summary { grid-template-columns: repeat(4, minmax(max-content, 1fr)); }
}
@page site-usage { size: A4 landscape; margin: 10mm; }
@media print {
  :global(body:has(.site-report)) { page: site-usage; }
  :global(body:has(.site-report) aside), :global(body:has(.site-report) header), .controls { display: none !important; }
  :global(.app-content:has(.site-report)) { margin: 0 !important; }
  .site-report, .site-report * { color: black !important; background: white !important; box-shadow: none !important; }
  .card, .summary { overflow: visible; }
  table { min-width: 0; }
  .summary { grid-template-columns: repeat(4, minmax(max-content, 1fr)); break-inside: avoid; }
  .summary strong { font-size: 12pt; }
  th, td { padding: 6px 4px; font-size: 9pt; white-space: nowrap; }
  thead { display: table-header-group; }
  tr { break-inside: avoid; }
}
</style>

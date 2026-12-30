import type { UsageLog } from '@/types'

type Row = UsageLog & { session_id?: string | null }
const total = (row: Row) => row.input_tokens + row.cache_read_tokens
const date = (row: Row) => Date.parse(row.created_at)
const time = (row: Row) => new Date(row.created_at).toLocaleString('zh-CN', { timeZone: 'Asia/Shanghai', hour12: false })

export function cacheWarnings(rows: Row[], now = Date.now()) {
  const groups = new Map<string, Row[]>()
  for (const row of rows) {
    if (!row.session_id?.trim() || !/^gemini/i.test(row.model) || !(total(row) > 0)) continue
    const key = JSON.stringify([row.user_id, row.api_key_id, row.session_id, row.model])
    const group = groups.get(key) ?? []
    group.push(row)
    groups.set(key, group)
  }
  const alerts = []
  for (const group of groups.values()) {
    // 首轮没有历史可复用。保留前一轮，便于判断输入长度变化。
    if (group.length < 4) continue
    group.sort((a, b) => date(a) - date(b) || a.id - b.id)
    const context = group.slice(-4)
    const recent = context.slice(1)
    const last = context[3]
    if (now - date(last) > 30 * 60000 || date(last) - date(recent[0]) > 5 * 60000) continue
    if (!recent.every(r => total(r) >= 30000 && r.cache_read_tokens / total(r) < 0.2)) continue

    const inputs = recent.reduce((n, r) => n + total(r), 0)
    const reads = recent.reduce((n, r) => n + r.cache_read_tokens, 0)
    const cost = recent.reduce((n, r) => n + r.actual_cost, 0)
    const tips = []
    if (recent.some((r, i) => total(r) < total(context[i]) * 0.95)) {
      tips.push('输入长度曾下降超过 5%。请核对客户端是否压缩或重写了历史消息，观察后续几轮命中率是否恢复。')
    }
    if (recent.some(r => r.inbound_endpoint === '/v1/chat/completions')) {
      tips.push('检测到 Chat Completions 入口，转发时可能涉及协议转换。若客户端支持，可改用 /v1/responses，保持模型和工具配置一致，连续对话后比较命中率。')
    }
    tips.push('检查会话标识是否稳定、系统提示和工具列表是否每轮变化。若持续低命中，请复制记录交给管理员核对上游缓存和用量回报。')
    const summary = '最近 3 次共输入 ' + inputs.toLocaleString('zh-CN') + ' Token，缓存命中率 ' +
      (100 * reads / inputs).toFixed(1) + '%，实际费用 $' + cost.toFixed(4) + '。'
    const details = context.map((r, i) => [time(r), i ? '记录 #' + r.id : '前一轮 #' + r.id,
      r.inbound_endpoint || '入口未知', '总输入 ' + total(r), '缓存读取 ' + r.cache_read_tokens,
      '费用 $' + r.actual_cost.toFixed(4)].join(' · '))
    const report = [last.model + ' 缓存低命中（北京时间）', summary, ...details, '排查建议', ...tips].join('\n')
    alerts.push({ id: last.id, model: last.model, summary, tips, report, time: time(last), at: date(last) })
  }
  return alerts.sort((a, b) => b.at - a.at)
}

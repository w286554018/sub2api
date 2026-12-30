import type { MonitorSample } from '@/api/channelMonitorV3'

export const HISTORY_HOURS = 12

export interface Outage {
  first: string
  last: string
  recovered?: string
  interrupted?: boolean
}

export function probeTimeline(samples: MonitorSample[], now: number, minutes: number) {
  const step = minutes * 60_000
  const current = Math.floor(now / step) * step
  const bySlot = new Map(samples.map(sample => [Date.parse(sample.slot), sample]))
  const count = HISTORY_HOURS * 60 / minutes
  const cells = Array.from({ length: count }, (_, i) => {
    const slot = current - (count - 1 - i) * step
    return { slot, sample: bySlot.get(slot) }
  })
  const finished = samples.filter(sample => sample.outcome !== 'running')
  const latest = finished[finished.length - 1]
  const lastSuccess = [...finished].reverse().find(sample => sample.outcome === 'success')
  // 统计与色块使用同一组时段，排除缺测和在途记录。
  const recent = cells.flatMap(({ sample }) => sample && sample.outcome !== 'running' ? [sample] : [])
  const successes = recent.filter(sample => sample.outcome === 'success')
  const average = successes.length ? Math.round(successes.reduce((sum, sample) => sum + sample.latency_ms, 0) / successes.length) : null
  const rate = recent.length ? Math.round(100 * successes.length / recent.length) : null
  const outages: Outage[] = []
  let active: Outage | undefined
  let previous = 0
  for (const sample of finished) {
    const slot = Date.parse(sample.slot)
    if (active && slot - previous > step) {
      active.interrupted = true
      active = undefined
    }
    if (sample.outcome === 'failure') {
      if (!active) {
        active = { first: sample.at, last: sample.at }
        outages.push(active)
      }
      active.last = sample.at
    } else if (active) {
      active.recovered = sample.at
      active = undefined
    }
    previous = slot
  }
  // 给在途检测留出超时和调度余量。
  const pending = bySlot.get(current)?.outcome === 'running' && now - current < 180_000
  const stale = !latest || now - Date.parse(latest.slot) > step + 180_000
  if (active && stale) active.interrupted = true
  return { cells, latest, lastSuccess, average, rate, pending, stale, active, outages: outages.reverse() }
}

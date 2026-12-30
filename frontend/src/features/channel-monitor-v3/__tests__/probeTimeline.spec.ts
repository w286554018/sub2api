import { describe, expect, it } from 'vitest'
import type { MonitorSample } from '@/api/channelMonitorV3'
import { probeTimeline } from '../probeTimeline'

const start = Date.parse('2026-12-26T01:00:00Z')
const minutes = (n: number) => start + n * 60_000
function sample(n: number, outcome: MonitorSample['outcome']): MonitorSample {
  const at = new Date(minutes(n)).toISOString()
  return { at, slot: at, outcome, latency_ms: 1000 + n }
}

describe('代表模型检测时间线', () => {
  it('按最近 12 小时统计，区分连续失败和首次恢复', () => {
    const samples = [sample(-120, 'failure'), sample(0, 'success'), sample(10, 'failure'), sample(20, 'failure')]
    const down = probeTimeline(samples, minutes(21), 10)
    expect(down.cells).toHaveLength(72)
    expect(down.active?.first).toBe(samples[2].at)
    expect(down.lastSuccess?.at).toBe(samples[1].at)
    expect(down.rate).toBe(25)
    expect(down.average).toBe(1000)
    const up = probeTimeline([...samples, sample(30, 'success')], minutes(31), 10)
    expect(up.active).toBeUndefined()
    expect(up.outages[0].recovered).toBe(sample(30, 'success').at)
  })
  it('跨日滚动时只计算可见时段中已完成的记录', () => {
    const samples = [sample(720, 'failure'), sample(730, 'success'), sample(1430, 'failure'), sample(1440, 'running')]
    const day = probeTimeline(samples, minutes(1441), 10)
    expect(day.cells[0].sample).toBe(samples[1])
    expect(day.cells[71].sample).toBe(samples[3])
    expect(day.rate).toBe(50)
    expect(day.average).toBe(1730)
    expect(day.outages).toHaveLength(2)
    expect(probeTimeline(samples, minutes(1450), 10).rate).toBe(0)
    expect(probeTimeline([], start, 15).cells).toHaveLength(48)
  })
  it('缺测会中断故障区间，未完成探测不计为失败', () => {
    const data = probeTimeline([sample(0, 'failure'), sample(20, 'success'), sample(30, 'running')], minutes(31), 10)
    expect(data.outages[0].interrupted).toBe(true)
    expect(data.pending).toBe(true)
    expect(data.rate).toBe(50)
    expect(probeTimeline([sample(0, 'success')], minutes(14), 10).stale).toBe(true)
    expect(probeTimeline([], start, 10).rate).toBeNull()
  })
})

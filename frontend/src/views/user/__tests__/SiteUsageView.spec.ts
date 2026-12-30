import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { WorkBook } from 'xlsx'
import SiteUsageView from '../SiteUsageView.vue'

const { get, writeFile } = vi.hoisted(() => ({ get: vi.fn(), writeFile: vi.fn() }))
vi.mock('@/api/client', () => ({ default: { get } }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('xlsx', async importOriginal => ({ ...await importOriginal<typeof import('xlsx')>(), writeFile }))

const rows = [
  { name: '第一位', claude: 12345.6789, codex: 0, gemini: 0, total: 12345.6789, requests: 123456, images: 31 },
  { name: '免费出图', claude: 0, codex: 0, gemini: 0, total: 0, requests: 1, images: 1 }
]
beforeEach(() => {
  vi.clearAllMocks()
  get.mockResolvedValue({ data: { group: 'default', can_switch: false, rows } })
})

describe('site usage report', () => {
  it('shows four amounts without grouping, keeping free images and whole counts in the table', async () => {
    const view = mount(SiteUsageView)
    await flushPromises()
    expect(get).toHaveBeenCalledWith('/usage/site-summary', { params: expect.objectContaining({ group: 'auto' }) })
    expect(view.findAll('.summary strong').map(el => el.text())).toEqual(['$12345.68', '$0.00', '$0.00', '$12345.68'])
    expect(view.find('.summary').text()).not.toMatch(/请求数|生图张数/)
    const table = view.findAll('tbody tr')
    expect(table[1].text()).toContain('免费出图')
    expect(table[2].findAll('td').slice(-2).map(cell => cell.text())).toEqual(['123457', '32'])
    expect(view.find('[aria-label="用户分组"]').exists()).toBe(false)
    view.unmount()
  })

  it('exports numeric cells with two decimal places and ungrouped whole counts', async () => {
    const view = mount(SiteUsageView)
    await flushPromises()
    await view.findAll('button').find(el => el.text() === '导出 Excel')!.trigger('click')
    await vi.waitFor(() => expect(writeFile).toHaveBeenCalledOnce(), { timeout: 5000 })
    const book: WorkBook = writeFile.mock.calls[0][0]
    const sheet = book.Sheets[book.SheetNames[0]]
    expect(sheet.C3).toMatchObject({ t: 'n', v: 12345.6789, z: '0.00' })
    expect(sheet.F5).toMatchObject({ t: 'n', v: 12345.6789, z: '0.00' })
    expect(sheet.G3).toMatchObject({ t: 'n', v: 123456, z: '0' })
    expect(sheet.H5).toMatchObject({ t: 'n', v: 32, z: '0' })
    view.unmount()
  })
})

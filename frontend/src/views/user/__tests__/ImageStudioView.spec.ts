import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, it, vi } from 'vitest'
import ImageStudioView from '../ImageStudioView.vue'
import ImageDailyUsage from '../ImageDailyUsage.vue'

const { post, get } = vi.hoisted(() => ({ post: vi.fn(), get: vi.fn() }))
vi.mock('@/api/client', () => ({ default: { post, get } }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
afterEach(() => vi.unstubAllGlobals())

it('按出图张数汇总近七日，批次结束后刷新且仅管理员有全站列', async () => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
  const days = Array.from({ length: 30 }, (_, i) => ({ date: '2026-12-' + (31 - i), images: i === 0 ? 4 : 1 }))
  get.mockResolvedValueOnce({ data: days })
  const view = mount(ImageDailyUsage, { props: { busy: true } })
  try {
    await flushPromises()
    expect(view.text()).toContain('今日生图 4 张')
    expect(view.text()).toContain('近 7 天 10 张')
    expect(view.text()).not.toContain('全站')
    get.mockResolvedValueOnce({ data: days.map(day => ({ ...day, images: 6, site: 9 })) })
    await view.setProps({ busy: false })
    await vi.advanceTimersByTimeAsync(1500)
    expect(view.text()).toContain('全站今日 9 张')
    await view.get('button[aria-controls]').trigger('click')
    expect(view.findAll('tbody tr')).toHaveLength(30)
    expect(view.get('tbody tr').text()).toContain('6 张')
  } finally {
    view.unmount()
    vi.useRealTimers()
  }
})

it('offers five labeled models with the same eight sizes', async () => {
  const view = mount(ImageStudioView)
  const [model, size] = view.findAll('select')
  expect(model.element.value).toBe('gpt-image-2.6-sunburst')
  expect(model.findAll('option').map(option => option.text())).toEqual([
    'gpt-image-2.6-sunburst（精细）', 'gpt-image-2.6-flare（快速）',
    'gpt-image-2.5-sunburst（精细）', 'gpt-image-2.5-flare（快速）',
    'gpt-image-2（日常）'
  ])
  await size.setValue('3840x2160')
  await model.setValue('gpt-image-2')
  expect(size.findAll('option')).toHaveLength(8)
  expect(size.element.value).toBe('3840x2160')
  view.unmount()
})

it('uses the logged-in session and high quality, then releases previews', async () => {
  const revoke = vi.fn()
  vi.stubGlobal('URL', { createObjectURL: vi.fn().mockReturnValueOnce('blob:first').mockReturnValue('blob:second'), revokeObjectURL: revoke })
  vi.stubGlobal('Image', class { decode() { return Promise.resolve() } })
  post.mockResolvedValue({ data: { data: [{ b64_json: 'YWJj' }] } })
  const view = mount(ImageStudioView)
  await view.get('textarea').setValue('test')
  await view.findAll('select')[1].setValue('3840x2160')
  await view.get('form').trigger('submit')
  await flushPromises()
  expect(post).toHaveBeenCalledWith('/image-studio/images/generations', {
    model: 'gpt-image-2.6-sunburst', prompt: 'test', size: '3840x2160', quality: 'high',
    output_format: 'png', response_format: 'b64_json'
  }, expect.objectContaining({ signal: expect.any(AbortSignal) }))
  expect(view.get('a[download]').attributes('href')).toBe('blob:first')
  await view.get('form').trigger('submit')
  await flushPromises()
  expect(view.findAll('li')).toHaveLength(2)
  expect(revoke).not.toHaveBeenCalled()
  expect(view.findAll('li a').map(link => link.attributes('href'))).toEqual(['blob:second', 'blob:first'])
  view.unmount()
  expect(revoke).toHaveBeenCalledWith('blob:first')
  expect(revoke).toHaveBeenCalledWith('blob:second')
})

it('edits a gallery image as multipart and clears all blobs on pagehide', async () => {
  let id = 0
  const revoke = vi.fn()
  vi.stubGlobal('URL', { createObjectURL: () => 'blob:' + ++id, revokeObjectURL: revoke })
  vi.stubGlobal('Image', class { decode() { return Promise.resolve() } })
  post.mockResolvedValue({ data: { data: [{ b64_json: 'YWJj' }] } })
  const view = mount(ImageStudioView)
  await view.get('textarea').setValue('lake')
  await view.findAll('select')[3].setValue('2')
  await view.get('form').trigger('submit')
  await flushPromises()
  expect(view.findAll('li')).toHaveLength(2)
  await view.get('header button').trigger('click')
  await view.get('textarea').setValue('add a boat')
  await view.get('form').trigger('submit')
  await flushPromises()
  const [path, form] = post.mock.calls.at(-1)!
  expect(path).toBe('/image-studio/images/edits')
  expect(form.get('image').type).toBe('image/png')
  expect(form.get('prompt')).toBe('add a boat')
  expect(form.get('model')).toBe('gpt-image-2.6-sunburst')
  expect(view.findAll('li')).toHaveLength(3)
  window.dispatchEvent(new Event('pagehide'))
  await flushPromises()
  expect(view.findAll('li')).toHaveLength(0)
  expect(revoke).toHaveBeenCalledTimes(4)
  view.unmount()
  expect(revoke).toHaveBeenCalledTimes(4)
})

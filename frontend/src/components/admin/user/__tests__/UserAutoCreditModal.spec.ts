import { flushPromises, mount, enableAutoUnmount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import UserAutoCreditModal from '../UserAutoCreditModal.vue'
import en from '@/i18n/locales/en/autoCredit'
import zh from '@/i18n/locales/zh/autoCredit'
import type { AutoCreditState } from '@/api/admin/autoCredit'
import type { AdminUser } from '@/types'
const mocks = vi.hoisted(() => ({ getAutoCredit: vi.fn(), saveAutoCredit: vi.fn(), settleAutoCredit: vi.fn(), role: 'admin' }))
vi.mock('@/api/admin/autoCredit', () => mocks)
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ isAdmin: mocks.role === 'admin', user: { id: 41 } }) }))
enableAutoUnmount(afterEach)
function state(): AutoCreditState {
  return { config: { enabled: true, version: 3, threshold: '1.00000001', amount: '5.00000001', cap: '10.00000001' }, outstanding: '5.00000001', cap_blocked: true, has_more: true, next_before_id: 9,
    entries: [{ id: 9, user_id: 2, epoch: 0, source: 'auto_credit', trigger: 'initial-admission', amount: '5.00000001', balance_before: '0.00000000', balance_after: '5.00000001', note: '自动充值需索取费用', status: 'pending', created_at: '2026-11-04T00:00:00Z', settled_at: null, settled_by: null }] }
}
function render(locale = 'en') {
  return mount(UserAutoCreditModal, { attachTo: document.body, props: { show: true, user: { id: 2, email: 'fixture@example.invalid' } as AdminUser },
    global: { plugins: [createI18n({ legacy: false, locale, messages: { en: { autoCredit: en }, zh: { autoCredit: zh } } })], stubs: { BaseDialog: { template: '<div><slot/><slot name="footer"/></div>' }, NewFeatureBadge: true } } })
}
beforeEach(() => { HTMLElement.prototype.scrollIntoView = vi.fn(); vi.clearAllMocks(); mocks.role = 'admin'; mocks.getAutoCredit.mockResolvedValue(state()); mocks.saveAutoCredit.mockResolvedValue(state()); mocks.settleAutoCredit.mockResolvedValue({ ...state(), entries: [], outstanding: '0.00000000' }) })
describe('VIP auto credit', () => {
  it.each(['en', 'zh'])('defaults legacy notifications off and persists explicit true/false in %s', async locale => {
    const w = render(locale); await flushPromises()
    expect((w.get('[name="notify_email"]').element as HTMLInputElement).checked).toBe(false)
    mocks.saveAutoCredit.mockImplementation(async (_id, config) => ({ ...state(), config }))
    await w.get('[name="notify_email"]').setValue(true)
    await w.get('form').trigger('submit'); await flushPromises()
    expect(mocks.saveAutoCredit).toHaveBeenLastCalledWith(2, expect.objectContaining({ notify_email: true, threshold: '1.00000001', amount: '5.00000001', cap: '10.00000001' }))
    expect((w.get('[name="notify_email"]').element as HTMLInputElement).checked).toBe(true)
    mocks.getAutoCredit.mockResolvedValue({ ...state(), config: { ...state().config, notify_email: true } })
    await w.setProps({ show: false }); await w.setProps({ show: true }); await flushPromises()
    expect((w.get('[name="notify_email"]').element as HTMLInputElement).checked).toBe(true)
    await w.get('[name="notify_email"]').setValue(false)
    await w.get('form').trigger('submit'); await flushPromises()
    expect(mocks.saveAutoCredit).toHaveBeenLastCalledWith(2, expect.objectContaining({ notify_email: false }))
  })
  it('edits fixed advances without changing precision or granting postpaid access', async () => {
    const w = render(); await flushPromises()
    expect((w.get('[name="mode"][value="fixed"]').element as HTMLInputElement).checked).toBe(true)
    await w.get('[name="amount"]').setValue('5.12345678')
    await w.get('form').trigger('submit'); await flushPromises()
    expect(mocks.saveAutoCredit).toHaveBeenCalledWith(2, {
      version: 3, enabled: true, notify_email: false, threshold: '1.00000001', amount: '5.12345678', cap: '10.00000001'
    })
    await w.get('[name="mode"][value="vip"]').setValue(true)
    await w.get('form').trigger('submit'); await flushPromises()
    expect(mocks.saveAutoCredit).toHaveBeenLastCalledWith(2, { version: 3, enabled: true })
  })
  it('sends explicit nulls when clearing a disabled fixed advance', async () => {
    const w = render(); await flushPromises()
    await w.get('[name="enabled"]').setValue(false)
    await w.get('[name="cap"]').setValue('')
    await w.get('form').trigger('submit'); await flushPromises()
    expect(mocks.saveAutoCredit).toHaveBeenCalledWith(2, expect.objectContaining({ enabled: false, cap: null }))
  })
  it.each(['en', 'zh'])('shows postpaid membership without top-up settings and supports downgrades in %s', async locale => {
    mocks.getAutoCredit.mockResolvedValue({ ...state(), config: { enabled: false, postpaid: true, version: 3 } })
    const w = render(locale); await flushPromises()
    expect((w.get('[name="mode"][value="vip"]').element as HTMLInputElement).checked).toBe(true)
    expect(w.find('[name="cap"], [name="amount"], [name="threshold"]').exists()).toBe(false)
    await w.get('[name="mode"][value="default"]').setValue(true)
    await w.get('form').trigger('submit'); await flushPromises()
    expect(mocks.saveAutoCredit).toHaveBeenCalledWith(2, { version: 3, enabled: false })
  })
  it('requires a second full-collection confirmation and supports older history', async () => {
    const w = render(); await flushPromises()
    await w.get('[data-testid="settle-9"]').trigger('click')
    expect(mocks.settleAutoCredit).not.toHaveBeenCalled()
    expect(w.get('[role="alertdialog"]').text()).toContain('$5.0000')
    expect(w.get('[role="alertdialog"]').text()).not.toContain('5.00000001')
    await w.get('[data-testid="confirm-settlement"]').trigger('click'); await flushPromises()
    expect(mocks.settleAutoCredit).toHaveBeenCalledWith(2, 9)
    await w.get('[data-testid="older-history"]').trigger('click'); await flushPromises()
    expect(mocks.getAutoCredit).toHaveBeenCalledWith(2, 'all', 9)
  })
  it.each(['en', 'zh'])('opens confirmation beside the selected entry and moves focus in %s', async locale => {
    const data = state()
    data.entries.push({ ...data.entries[0]!, id: 8, amount: '12.00000000' })
    mocks.getAutoCredit.mockResolvedValue(data)
    const w = render(locale); await flushPromises()
    await w.get('[data-testid="settle-9"]').trigger('click')
    const panel = w.get('[role="alertdialog"]')
    expect(w.findAll('article')[0]!.get('[role="alertdialog"]').element).toBe(panel.element)
    expect(document.activeElement).toBe(panel.element)
    expect(HTMLElement.prototype.scrollIntoView).toHaveBeenCalledWith({ block: 'nearest' })
    expect(mocks.settleAutoCredit).not.toHaveBeenCalled()
    await w.get('[data-testid="cancel-settlement"]').trigger('click')
    expect(w.find('[role="alertdialog"]').exists()).toBe(false)
    expect(mocks.settleAutoCredit).not.toHaveBeenCalled()
    await w.get('[data-testid="settle-8"]').trigger('click')
    expect(w.findAll('[role="alertdialog"]')).toHaveLength(1)
    expect(w.findAll('article')[1]!.get('[role="alertdialog"]').text()).toContain('$12.0000')
    await w.get('[data-testid="confirm-settlement"]').trigger('click'); await flushPromises()
    expect(mocks.settleAutoCredit).toHaveBeenCalledTimes(1)
    expect(mocks.settleAutoCredit).toHaveBeenCalledWith(2, 8)
    expect(w.find('[role="alertdialog"]').exists()).toBe(false)
  })
  it('keeps settlement failures visible beside the confirmation and prevents duplicate submits', async () => {
    let reject!: (reason: unknown) => void
    mocks.settleAutoCredit.mockImplementation(() => new Promise((_resolve, fail) => { reject = fail }))
    const w = render(); await flushPromises()
    await w.get('[data-testid="settle-9"]').trigger('click')
    await w.get('[data-testid="confirm-settlement"]').trigger('click')
    expect(w.get('[data-testid="confirm-settlement"]').attributes('disabled')).toBeDefined()
    await w.get('[data-testid="confirm-settlement"]').trigger('click')
    expect(mocks.settleAutoCredit).toHaveBeenCalledTimes(1)
    reject({ message: 'Collection failed; retry' }); await flushPromises()
    expect(w.get('[role="alertdialog"] [role="alert"]').text()).toContain('Collection failed; retry')
    expect(w.get('[data-testid="confirm-settlement"]').attributes('disabled')).toBeUndefined()
    expect(w.emitted('success')).toBeUndefined()
    await w.get('[data-testid="cancel-settlement"]').trigger('click')
    expect(w.find('[role="alert"]').exists()).toBe(false)
  })
  it('preserves input and shows a stale-save error', async () => {
    mocks.saveAutoCredit.mockRejectedValue({ message: 'Configuration changed; reload' })
    const w = render(); await flushPromises(); await w.get('form').trigger('submit'); await flushPromises()
    expect(w.get('[role="alert"]').text()).toContain('Configuration changed; reload')
    expect(w.emitted('close')).toBeUndefined()
  })
  it('starts new users prepaid and saves VIP advances only after an explicit selection', async () => {
    mocks.getAutoCredit.mockResolvedValue({ ...state(), config: { enabled: false, version: 0, threshold: null, amount: null, cap: null } })
    const w = render('zh'); await flushPromises()
    expect((w.get('[value="default"]').element as HTMLInputElement).checked).toBe(true)
    await w.get('[name="mode"][value="vip"]').setValue(true)
    expect(mocks.saveAutoCredit).not.toHaveBeenCalled()
    await w.get('form').trigger('submit'); await flushPromises()
    expect(mocks.saveAutoCredit).toHaveBeenCalledWith(2, { enabled: true, version: 0 })
    expect(w.get('[role="status"]').text()).toContain('已保存')
  })
  it('does not fetch or mutate for a non-administrator', async () => {
    mocks.role = 'user'; const w = render(); await flushPromises(); expect(mocks.getAutoCredit).not.toHaveBeenCalled(); expect(w.find('form').exists()).toBe(false)
  })
})

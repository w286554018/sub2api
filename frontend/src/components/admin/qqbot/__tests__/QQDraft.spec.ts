import { defineComponent, ref } from 'vue'
import { mount, flushPromises } from '@vue/test-utils'
import { expect, it } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'
import { createI18n } from 'vue-i18n'
import { useQQDraft } from '../useQQDraft'
import zh from '@/i18n/locales/zh'
import { answerQQConfirmation, currentQQConfirmation } from './confirmation'

it('protects dirty inactive KeepAlive tabs and unregisters them after leaving', async () => {
  const Draft = defineComponent({
    setup() { const form = ref({ value: 'saved' }); const draft = useQQDraft(form); return { form, draft } },
    template: '<div><input v-model="form.value" /><button @click="draft.markSaved()">Save</button></div>'
  })
  const Tabs = defineComponent({
    components: { Draft },
    template: '<KeepAlive><Draft :key="String($route.query.tab || 1)" /></KeepAlive>'
  })
  const router = createRouter({ history: createMemoryHistory(), routes: [
    { path: '/admin/qqbot/activities', component: Tabs }, { path: '/other', component: { template: '<p>Other</p>' } }
  ] })
  await router.push('/admin/qqbot/activities?tab=1')
  const wrapper = mount({ template: '<RouterView />' }, { global: { plugins: [router, createI18n({ legacy: false, locale: 'zh', messages: { zh } })] } })
  await flushPromises()
  await wrapper.get('input').setValue('draft')
  await router.push('/admin/qqbot/activities?tab=2'); await flushPromises()
  expect(currentQQConfirmation()).toBeUndefined()
  expect((wrapper.get('input').element as HTMLInputElement).value).toBe('saved')
  const leave = router.push('/other')
  await answerQQConfirmation(false)
  await leave
  expect(router.currentRoute.value.path).toBe('/admin/qqbot/activities')
  const event = new Event('beforeunload', { cancelable: true })
  window.dispatchEvent(event)
  expect(event.defaultPrevented).toBe(true)
  await router.push('/admin/qqbot/activities?tab=1'); await flushPromises()
  expect((wrapper.get('input').element as HTMLInputElement).value).toBe('draft')
  await wrapper.get('button').trigger('click')
  await router.push('/other'); await flushPromises()
  expect(router.currentRoute.value.path).toBe('/other')
  expect(currentQQConfirmation()).toBeUndefined()
  const clean = new Event('beforeunload', { cancelable: true })
  window.dispatchEvent(clean)
  expect(clean.defaultPrevented).toBe(false)
  wrapper.unmount()
})

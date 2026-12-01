import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { chooseSelectOption, selectModelValue } from '@/__tests__/helpers/select'
import ModelPlazaCurrencySettings from './ModelPlazaCurrencySettings.vue'
import { defaultPlazaCurrencySettings } from '@/utils/plazaCurrency'
import type { PlazaCurrencySettings } from '@/api/modelPlaza'

function render() {
 return mount(ModelPlazaCurrencySettings, { props: { modelValue: defaultPlazaCurrencySettings() }, global: { plugins: [createI18n({ legacy:false, locale:'en', missingWarn:false, fallbackWarn:false, messages:{en:{}} })] } })
}
describe('admin plaza display policy', () => {
 it('edits display currency and arbitrary platform overrides without payment fields', async () => {
  const wrapper=render()
  expect(selectModelValue(wrapper, '[data-testid="plaza-customer-currency"]')).toBe('USD')
  await chooseSelectOption(wrapper, '[data-testid="plaza-customer-currency"]', 'CNY')
  await wrapper.get('button.btn-secondary').trigger('click')
  await wrapper.get('[data-rule-target]').setValue(' CUSTOM-Provider ')
  await chooseSelectOption(wrapper, '[aria-label="admin.settings.features.modelPlaza.ruleCurrency"]', 'CNY')
  const value=wrapper.emitted('update:modelValue')!.at(-1)![0] as PlazaCurrencySettings
  expect(value.customer_currency).toBe('CNY')
  expect(value.official_platform_currencies).toEqual({'custom-provider':'CNY'})
  expect(value).not.toHaveProperty('balance_recharge_multiplier')
  expect(value.wallet_currency).toBe('USD')
  wrapper.unmount()
 })
})

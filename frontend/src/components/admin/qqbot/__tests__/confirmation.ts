import { flushPromises } from '@vue/test-utils'

export function currentQQConfirmation() {
  return Array.from(document.querySelectorAll<HTMLElement>('[role="dialog"]')).at(-1)
}

export async function answerQQConfirmation(confirmed: boolean) {
  await flushPromises()
  const buttons = currentQQConfirmation()?.querySelectorAll<HTMLButtonElement>('button')
  const button = buttons && buttons[buttons.length - (confirmed ? 1 : 2)]
  if (!button) throw new Error('QQ confirmation was not shown')
  button.click()
  await flushPromises()
}

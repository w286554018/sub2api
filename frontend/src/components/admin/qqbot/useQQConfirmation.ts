import { createVNode, getCurrentInstance, onBeforeUnmount, render } from 'vue'
import { useI18n } from 'vue-i18n'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'

export function useQQConfirmation() {
  const context = getCurrentInstance()?.appContext
  const { t } = useI18n()
  let pending: ((confirmed: boolean) => void) | undefined
  onBeforeUnmount(() => pending?.(false))

  return (message: string): Promise<boolean> => {
    if (pending) return Promise.resolve(false)
    return new Promise(resolve => {
      const host = document.createElement('div')
      document.body.append(host)
      const settle = (confirmed: boolean) => {
        if (pending !== settle) return
        pending = undefined
        render(null, host)
        host.remove()
        resolve(confirmed)
      }
      pending = settle
      // Route guards need to show the dialog while navigation is still pending.
      const dialog = createVNode(ConfirmDialog, {
        show: true,
        title: t('common.confirm'),
        message,
        onConfirm: () => settle(true),
        onCancel: () => settle(false),
      })
      if (context) dialog.appContext = context
      render(dialog, host)
    })
  }
}

<template>
  <BaseDialog :show="show" :title="t('autoCredit.group')" width="wide" @close="emit('close')">
    <p v-if="!auth.isAdmin" class="text-sm text-red-600">{{ t('autoCredit.restricted') }}</p>
    <div v-else class="space-y-5">
      <div class="flex flex-wrap items-center gap-2">
        <p class="break-all font-medium">{{ user?.email }}</p>
        <NewFeatureBadge :notice-id="NEW_FEATURE_NOTICES.vipAutoCredit" :user-id="auth.user?.id" />
      </div>
      <div v-if="error && !confirming" role="alert" class="rounded-lg bg-red-50 p-3 text-sm text-red-700 dark:bg-red-950/40 dark:text-red-300">{{ error }}</div>
      <p v-if="loading">{{ t('autoCredit.loading') }}</p>
      <template v-if="state">
        <div v-if="Number(state.outstanding) > 0 || state.cap_blocked" class="rounded-xl border border-amber-300 bg-amber-50 p-4 text-amber-900 dark:border-amber-700 dark:bg-amber-950/40 dark:text-amber-200">
          <p class="text-lg font-semibold" data-testid="outstanding">{{ t('autoCredit.debt', { amount: Number(state.outstanding).toFixed(4) }) }}</p>
          <p class="mt-1 text-sm">{{ t('autoCredit.note') }}</p>
          <p v-if="state.cap_blocked" class="mt-2 font-semibold" data-testid="cap-blocked">{{ t('autoCredit.blocked') }}</p>
        </div>
        <form class="space-y-3" @submit.prevent="save">
          <fieldset :disabled="busy || loading" class="grid gap-3 sm:grid-cols-3">
            <legend class="mb-2 text-sm text-gray-600 dark:text-gray-300">
              {{ t('autoCredit.currentGroup') }} · {{ t(state.config.postpaid ? 'autoCredit.vipGroup' : state.config.enabled ? 'autoCredit.fixedGroup' : 'autoCredit.defaultGroup') }}
            </legend>
            <label v-for="mode in modes" :key="mode" class="flex cursor-pointer items-start gap-3 rounded-xl border p-4"
              :class="form.mode === mode ? 'border-primary-500 bg-primary-50 dark:bg-primary-950/40' : 'border-gray-200 dark:border-dark-600'">
              <input v-model="form.mode" type="radio" name="mode" :value="mode" class="mt-1" />
              <span>
                <strong>{{ t(`autoCredit.${mode}Group`) }}</strong>
                <span class="mt-1 block text-sm text-gray-600 dark:text-gray-300">{{ t(`autoCredit.${mode}Help`) }}</span>
              </span>
            </label>
          </fieldset>
          <div v-if="form.mode === 'fixed'" class="space-y-3">
            <p class="text-sm text-gray-600 dark:text-gray-300">{{ t('autoCredit.explanation') }}</p>
            <label class="flex items-center gap-2 font-medium"><input v-model="form.enabled" type="checkbox" name="enabled" :disabled="busy || loading" />{{ t('autoCredit.enabled') }}</label>
            <div class="space-y-1">
              <div class="flex items-start gap-2">
                <label class="flex min-w-0 items-start gap-2 font-medium"><input v-model="form.notify_email" type="checkbox" name="notify_email" class="mt-1 shrink-0" :disabled="busy || loading" /><span>{{ t('autoCredit.notifyEmail') }}</span></label>
                <NewFeatureBadge :notice-id="NEW_FEATURE_NOTICES.vipAutoCreditEmail" :user-id="auth.user?.id" />
              </div>
              <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('autoCredit.notifyEmailHelp') }}</p>
            </div>
            <div class="grid gap-3 sm:grid-cols-3">
              <label v-for="field in moneyFields" :key="field" class="block text-sm">
                <span class="mb-1 block">{{ t(`autoCredit.${field}`) }}</span>
                <input v-model="form[field]" :name="field" type="text" inputmode="decimal" maxlength="16" autocomplete="off" class="input w-full" :disabled="busy || loading" :required="form.enabled" />
              </label>
            </div>
            <p class="text-xs text-gray-500 dark:text-gray-400">{{ t('autoCredit.precision') }}</p>
          </div>
          <button type="submit" class="btn btn-primary" :disabled="busy || loading">{{ t('autoCredit.save') }}</button>
          <p v-if="saved" role="status" class="text-sm text-emerald-700 dark:text-emerald-300">{{ t('autoCredit.saved') }}</p>
        </form>
        <section v-if="state.entries.length || state.has_more || status !== 'all'" class="space-y-3" :aria-label="t('autoCredit.history')">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h4 class="font-semibold">{{ t('autoCredit.history') }}</h4>
            <Select v-model="status" :disabled="busy || loading" class="w-auto" :aria-label="t('autoCredit.history')" :options="statuses.map(value => ({ value, label: t(`autoCredit.${value}`) }))" @change="load()" />
          </div>
          <p v-if="!state.entries.length" class="text-sm text-gray-500">{{ t('autoCredit.noHistory') }}</p>
          <article v-for="entry in state.entries" :key="entry.id" class="rounded-xl border border-gray-200 p-3 dark:border-dark-600">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <p class="font-semibold">#{{ entry.id }} · ${{ Number(entry.amount).toFixed(4) }}</p>
              <span :class="entry.status === 'pending' ? 'text-amber-700 dark:text-amber-300' : 'text-emerald-700 dark:text-emerald-300'">{{ t(`autoCredit.${entry.status}`) }}</span>
            </div>
            <p class="mt-1 text-xs text-gray-500">{{ entry.created_at }} · {{ t('autoCredit.beforeAfter', { before: Number(entry.balance_before).toFixed(4), after: Number(entry.balance_after).toFixed(4) }) }}</p>
            <p class="mt-2 break-words text-sm">{{ entry.note }}</p>
            <p v-if="entry.settled_by" class="mt-1 text-xs text-gray-500">{{ t('autoCredit.collectedBy', { id: entry.settled_by }) }} · {{ entry.settled_at }}</p>
            <button v-if="entry.status === 'pending'" type="button" :data-testid="`settle-${entry.id}`" class="btn btn-secondary mt-3" :disabled="busy || loading" @click="requestSettlement(entry)">{{ t('autoCredit.settle') }}</button>
            <div v-if="confirming?.id === entry.id" ref="confirmationPanels" tabindex="-1" role="alertdialog" :aria-label="t('autoCredit.settle')" class="mt-3 rounded-xl border-2 border-amber-500 bg-amber-50 p-4 dark:bg-amber-950/40">
              <p>{{ t('autoCredit.confirmation', { id: entry.id, amount: Number(entry.amount).toFixed(4) }) }}</p>
              <p v-if="error" role="alert" class="mt-2 text-sm text-red-700 dark:text-red-300">{{ error }}</p>
              <div class="mt-3 flex flex-wrap gap-2">
                <button type="button" data-testid="confirm-settlement" class="btn btn-primary" :disabled="busy" @click="settle">{{ t('autoCredit.confirm') }}</button>
                <button type="button" class="btn btn-secondary" :disabled="busy" data-testid="cancel-settlement" @click="cancelSettlement">{{ t('autoCredit.cancel') }}</button>
              </div>
            </div>
          </article>
          <button v-if="state.has_more" type="button" data-testid="older-history" class="btn btn-secondary" :disabled="busy || loading" @click="load(true)">{{ t('autoCredit.more') }}</button>
        </section>
      </template>
      <button type="button" class="btn btn-secondary" :disabled="busy || loading" @click="load()">{{ t('autoCredit.reload') }}</button>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { nextTick, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import NewFeatureBadge from '@/components/common/NewFeatureBadge.vue'
import { NEW_FEATURE_NOTICES } from '@/constants/newFeatureNotices'
import { useAuthStore } from '@/stores/auth'
import { getAutoCredit, saveAutoCredit, settleAutoCredit, type AutoCreditEntry, type AutoCreditState, type CreditStatus } from '@/api/admin/autoCredit'
import type { AdminUser } from '@/types'
const props = defineProps<{ show: boolean; user: AdminUser | null }>()
const emit = defineEmits<{ (event: 'close'): void; (event: 'success'): void }>()
const { t } = useI18n()
const auth = useAuthStore()
const state = ref<AutoCreditState | null>(null)
const status = ref<CreditStatus>('all')
const statuses: CreditStatus[] = ['all', 'pending', 'settled']
const modes = ['default', 'vip', 'fixed'] as const
const moneyFields = ['threshold', 'amount', 'cap'] as const
const form = reactive({ mode: 'default' as (typeof modes)[number], enabled: false, notify_email: false, threshold: '', amount: '', cap: '' })
const error = ref('')
const loading = ref(false)
const busy = ref(false)
const saved = ref(false)
watch(form, () => { saved.value = false }, { flush: 'sync' })
const confirming = ref<AutoCreditEntry | null>(null)
const confirmationPanels = ref<HTMLElement[]>([])
let generation = 0
async function requestSettlement(entry: AutoCreditEntry) {
  if (!auth.isAdmin || busy.value || loading.value || entry.status !== 'pending') return
  error.value = ''
  confirming.value = entry
  await nextTick()
  const panel = confirmationPanels.value[0]
  panel?.focus({ preventScroll: true })
  panel?.scrollIntoView({ block: 'nearest' })
}
function cancelSettlement() {
  if (busy.value) return
  confirming.value = null
  error.value = ''
}
function message(e: unknown): string {
  if (e && typeof e === 'object' && 'reason' in e) {
    if (e.reason === 'AUTO_CREDIT_INVALID') return t('autoCredit.invalid')
    if (e.reason === 'AUTO_CREDIT_CONFLICT') return t('autoCredit.conflict')
  }
  return e && typeof e === 'object' && 'message' in e && typeof e.message === 'string' ? e.message : t('autoCredit.error')
}
function apply(s: AutoCreditState) {
  state.value = s
  form.mode = s.config.postpaid ? 'vip' : s.config.enabled ? 'fixed' : 'default'
  form.enabled = s.config.enabled
  form.notify_email = s.config.notify_email ?? false
  for (const field of moneyFields) form[field] = s.config[field] ?? ''
}
async function load(older = false) {
  if (!props.show || !props.user || !auth.isAdmin) return
  const current = ++generation
  loading.value = true; error.value = ''; confirming.value = null
  try {
    const s = await getAutoCredit(props.user.id, status.value, older ? state.value?.next_before_id ?? 0 : 0)
    if (current !== generation) return
    if (older && state.value) state.value = { ...s, config: state.value.config, entries: [...state.value.entries, ...s.entries] }
    else apply(s)
  } catch (e) { if (current === generation) error.value = message(e) }
  finally { if (current === generation) loading.value = false }
}
async function save() {
  if (!auth.isAdmin || !props.user || !state.value || busy.value || loading.value) return
  const current = generation
  busy.value = true; error.value = ''
  try {
    const { version } = state.value.config
    const s = await saveAutoCredit(props.user.id, form.mode === 'fixed' ? {
      version, enabled: form.enabled, notify_email: form.notify_email,
      threshold: form.threshold.trim() || null, amount: form.amount.trim() || null, cap: form.cap.trim() || null
    } : { version, enabled: form.mode === 'vip' })
    if (current !== generation) return
    status.value = 'all'; confirming.value = null; apply(s); saved.value = true; emit('success')
  } catch (e) { if (current === generation) error.value = message(e) }
  finally { busy.value = false }
}
async function settle() {
  if (!auth.isAdmin || !props.user || !confirming.value || busy.value) return
  const current = generation
  busy.value = true; error.value = ''
  try {
    const s = await settleAutoCredit(props.user.id, confirming.value.id)
    if (current !== generation) return
    status.value = 'all'; confirming.value = null; apply(s); emit('success')
  } catch (e) { if (current === generation) error.value = message(e) }
  finally { busy.value = false }
}
watch(() => [props.show, props.user?.id, auth.isAdmin], () => {
  saved.value = false
  generation++; state.value = null; confirming.value = null; status.value = 'all'; error.value = ''; loading.value = false
  void load()
}, { immediate: true })
</script>

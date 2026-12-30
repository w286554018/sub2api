<template>
  <div ref="root" class="relative" @keydown.esc="closeAndFocus">
    <button ref="trigger" type="button" class="btn-ghost btn-icon" :aria-label="label" :title="label" :aria-expanded="open" aria-controls="customer-theme-picker" @click="toggle">
      <Icon name="sun" size="md" />
    </button>
    <div v-if="open" id="customer-theme-picker" class="fixed right-2 top-16 z-50 mt-2 w-72 max-w-[calc(100vw-1rem)] rounded-2xl border border-[#ebedf0] bg-white/95 p-4 shadow-[0_12px_36px_rgba(15,23,42,0.12)] backdrop-blur-xl dark:border-white/[0.10] dark:bg-[#181b22]/95 sm:absolute sm:right-0 sm:top-full">
      <fieldset>
        <legend class="mb-3 text-sm font-semibold text-[#1f2329] dark:text-[#f1f5f9]">{{ label }}</legend>
        <label class="mb-2.5 flex cursor-pointer items-center gap-2 rounded-xl border border-[#ebedf0] bg-[#f7f8fa] px-3 py-2 text-sm text-[#1f2329] transition-colors hover:bg-[#eef3f9] dark:border-white/[0.08] dark:bg-white/[0.05] dark:text-[#f1f5f9]">
          <input type="radio" name="customer-preset" class="accent-[#1677ff] dark:accent-[#60a5fa]" :checked="preset === null" @change="setPreset(null)">
          {{ zh ? '跟随站点主题' : 'Site default' }}
        </label>
        <div class="grid grid-cols-2 gap-2">
          <label v-for="item in THEME_PRESETS" :key="item.id" class="flex min-h-10 cursor-pointer items-center gap-2 rounded-xl border border-[#ebedf0] px-2.5 py-2 text-sm text-[#1f2329] transition-colors hover:bg-[#f4f6f9] dark:border-white/[0.08] dark:text-[#f1f5f9] dark:hover:bg-white/[0.05]" :style="{ borderColor: preset === item.id ? swatch(item) : undefined }">
            <input type="radio" name="customer-preset" class="accent-[#1677ff] dark:accent-[#60a5fa]" :value="item.id" :checked="preset === item.id" @change="setPreset(item.id)">
            <span class="h-3 w-3 shrink-0 rounded-full ring-1 ring-black/10 dark:ring-white/15" :style="{ background: swatch(item) }" aria-hidden="true" />
            {{ zh ? item.zh : item.en }}
          </label>
        </div>
      </fieldset>
      <fieldset class="mt-4 border-t border-black/[0.06] pt-3 dark:border-white/[0.08]">
        <legend class="px-1 text-xs font-semibold text-[#64748b] dark:text-[#94a3b8]">{{ zh ? '明暗模式' : 'Color mode' }}</legend>
        <div class="flex flex-wrap gap-3">
          <label class="flex min-h-9 cursor-pointer items-center gap-1.5 text-sm text-[#1f2329] dark:text-[#f1f5f9]">
            <input type="radio" name="customer-mode" class="accent-[#1677ff] dark:accent-[#60a5fa]" :checked="override === null" @change="setPreference(null)">
            {{ zh ? '站点默认' : 'Site default' }}
          </label>
          <label v-for="mode in modes" :key="mode.id" class="flex min-h-9 cursor-pointer items-center gap-1.5 text-sm text-[#1f2329] dark:text-[#f1f5f9]">
            <input type="radio" name="customer-mode" class="accent-[#1677ff] dark:accent-[#60a5fa]" :checked="override === mode.id" @change="setPreference(mode.id)">
            {{ zh ? mode.zh : mode.en }}
          </label>
        </div>
      </fieldset>
      <p class="mt-2 text-xs text-[#64748b] dark:text-[#94a3b8]">{{ zh ? '仅保存在当前浏览器。可随时恢复站点主题。' : 'Saved in this browser. Restore the site theme at any time.' }}</p>
    </div>
  </div>
</template>
<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { THEME_PRESETS, useSiteColorMode, useSiteTheme } from '@/composables/useSiteTheme'
import { paletteHex } from '@/theme/palettes'
const { locale } = useI18n()
const zh = computed(() => locale.value.startsWith('zh'))
const label = computed(() => zh.value ? '外观与主题' : 'Appearance and themes')
const { preset, setPreset } = useSiteTheme()
const { override, setPreference } = useSiteColorMode()
const open = ref(false)
const root = ref<HTMLElement | null>(null)
const trigger = ref<HTMLButtonElement | null>(null)
const modes = [{ id: 'light', zh: '浅色', en: 'Light' }, { id: 'dark', zh: '深色', en: 'Dark' }, { id: 'system', zh: '系统', en: 'System' }] as const
const swatch = (item: typeof THEME_PRESETS[number]) => item.primary === 'black' ? '#1f2329' : item.primary === 'blue' ? '#1677ff' : paletteHex(item.primary, 600)
async function toggle() {
  open.value = !open.value
  if (open.value) { await nextTick(); root.value?.querySelector<HTMLInputElement>('input:checked')?.focus() }
}
function closeAndFocus() { open.value = false; trigger.value?.focus() }
function outside(event: PointerEvent) { if (!root.value?.contains(event.target as Node)) open.value = false }
onMounted(() => document.addEventListener('pointerdown', outside))
onBeforeUnmount(() => document.removeEventListener('pointerdown', outside))
</script>

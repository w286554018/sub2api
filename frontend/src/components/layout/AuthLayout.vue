<template>
  <div class="relative flex min-h-screen items-center justify-center overflow-hidden bg-[#f7f8fa] p-4 dark:bg-[#0f1115]">

    <!-- Content Container -->
    <div class="relative z-10 w-full max-w-md">
      <!-- Logo/Brand -->
      <div class="mb-8 text-center">
        <!-- Custom Logo or Default Logo -->
        <template v-if="settingsLoaded">
          <div
            class="mb-4 inline-flex h-16 w-16 items-center justify-center overflow-hidden rounded-[18px] shadow-[0_8px_24px_rgba(22,119,255,0.16)] ring-1 ring-black/[0.06] dark:ring-white/[0.12]"
          >
            <img :src="siteLogo || '/assets/zhou-mark.svg'" alt="Logo" class="h-full w-full object-contain" />
          </div>
          <h1 class="mb-2 text-3xl font-semibold text-[#1f2329] dark:text-[#f1f5f9]">
            {{ siteName }}
          </h1>
          <p class="text-sm text-[#64748b] dark:text-[#94a3b8]">
            {{ siteSubtitle }}
          </p>
        </template>
      </div>

      <!-- Card Container -->
      <div class="rounded-2xl border border-[#ebedf0] bg-white p-8 shadow-[0_6px_28px_rgba(15,23,42,0.06)] dark:border-white/[0.08] dark:bg-[#181b22]">
        <slot />
      </div>

      <!-- Footer Links -->
      <div class="mt-6 text-center text-sm">
        <slot name="footer" />
      </div>

      <!-- Copyright -->
      <div class="mt-8 text-center text-xs text-[#86868b]">
        &copy; {{ currentYear }} {{ siteName }}. All rights reserved.
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'

const appStore = useAppStore()

const siteName = computed(() => appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || 'Subscription to API Conversion Platform')
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)

const currentYear = computed(() => new Date().getFullYear())

onMounted(() => {
  appStore.fetchPublicSettings()
})
</script>

<style scoped>
</style>

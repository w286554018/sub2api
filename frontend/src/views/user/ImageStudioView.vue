<template>
  <AppLayout>
    <div class="grid gap-5 lg:grid-cols-[340px_minmax(0,1fr)]">
      <form class="card min-w-0 space-y-4 self-start p-5" @submit.prevent="generate">
        <p class="text-xs font-medium text-[#64748b] dark:text-[#94a3b8]">生图和改图按实际用量计入当前用户。</p>
        <fieldset class="space-y-4" :disabled="busy">
          <div class="segmented-control grid grid-cols-2 gap-1" role="group" aria-label="创作模式">
            <button v-for="mode in modes" :key="mode" type="button" class="mode" :aria-pressed="mode === currentMode" @click="currentMode = mode">{{ mode }}</button>
          </div>
          <div v-if="editing" class="space-y-2">
            <div v-if="source" class="flex items-center gap-3 rounded-xl border border-[#ebedf0] bg-[#f7f8fa] p-2 dark:border-white/[0.10] dark:bg-white/[0.04]">
              <img :src="source.url" class="h-16 w-16 rounded object-contain" alt="改图原图" />
              <span class="min-w-0 flex-1 truncate text-sm">{{ source.name }}</span>
              <button type="button" class="text-sm text-red-600" @click="clearSource">移除</button>
            </div>
            <label class="cursor-pointer rounded-xl border border-dashed border-[#cbd5e1] bg-[#f7f8fa]/80 p-3 text-center font-medium text-[#1f2329] transition-colors hover:border-[#1677ff]/50 hover:bg-[#eaf3ff]/50 focus-within:ring-2 dark:border-white/[0.18] dark:bg-white/[0.04] dark:text-[#f1f5f9]">
              {{ source ? '更换原图' : '上传原图' }}
              <input type="file" accept="image/png,image/jpeg,image/webp" class="sr-only" @change="upload" />
            </label>
            <p class="text-xs text-[#64748b] dark:text-[#94a3b8]">支持 PNG、JPG、WebP，最大 20 MB。也可选用画布中的图片。</p>
          </div>
          <label>{{ editing ? '修改要求' : '画面描述' }}<textarea v-model="prompt" class="input resize-y" rows="4" :placeholder="editing ? '说明要修改和保留的部分…' : '描述主体、环境、构图和光线…'" required /></label>
          <label>模型<select v-model="model" class="input min-w-0 text-sm">
            <option v-for="[id, label] in models" :key="id" :value="id">{{ id }}（{{ label }}）</option>
          </select></label>
          <label>分辨率与比例<select v-model="size" class="input">
            <option v-for="[pixels, label] in sizes" :key="pixels" :value="pixels">{{ label }} · {{ pixels }}</option>
          </select></label>
          <div class="grid grid-cols-2 gap-3">
            <label>质量<select v-model="quality" class="input">
            <option value="low">低</option><option value="medium">中</option><option value="high">高</option>
          </select></label>
            <label>张数<select v-model.number="count" class="input">
              <option v-for="n in 4" :key="n" :value="n">{{ n }} 张</option>
            </select></label>
          </div>
        </fieldset>
        <button class="btn btn-primary w-full" :disabled="busy || !prompt.trim() || (editing && !source)">
          {{ busy ? '正在生成 ' + progress + ' / ' + count : editing ? '生成修改图' : '生成图片' }}
        </button>
        <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>
      </form>
      <section class="card flex min-w-0 flex-col gap-4 p-5">
        <header class="flex flex-wrap items-center justify-between gap-3">
          <h2 class="text-[15px] font-semibold text-[#1f2329] dark:text-[#f1f5f9]">我的画布<span v-if="pictures.length" class="font-normal text-[#64748b] dark:text-[#94a3b8]"> · {{ pictures.length }} 张</span></h2>
          <div v-if="selected" class="flex flex-wrap items-center gap-3">
            <span class="text-xs font-mono text-[#64748b] dark:text-[#94a3b8]">{{ selected.dimensions }}</span>
            <button type="button" class="btn btn-secondary" :disabled="busy" @click="edit(selected)">用这张改图</button>
            <a class="btn btn-primary" :href="selected.url" :download="selected.name">下载 PNG</a>
          </div>
        </header>
        <ImageDailyUsage :busy="busy" />
        <p class="rounded-xl border border-[#ebedf0] bg-[#f7f8fa] px-3.5 py-2.5 text-xs text-[#64748b] dark:border-white/[0.08] dark:bg-white/[0.04] dark:text-[#94a3b8]">图片仅临时保留在本页。请及时下载，刷新、离开或关闭画布后将清空。</p>
        <div class="stage grid min-h-72 flex-1 place-items-center rounded-xl border border-[#ebedf0] p-5 dark:border-white/[0.07]" :aria-busy="busy">
          <img v-if="selected" class="max-h-[56vh] max-w-full object-contain" :src="selected.url" alt="选中的画布图片" />
          <img v-else-if="editing && source" class="max-h-[56vh] max-w-full object-contain" :src="source.url" alt="原图预览" />
          <div v-else class="grid w-full max-w-md place-items-center">
            <div class="grid w-3/4 place-items-center rounded-2xl border border-dashed border-[#cbd5e1] bg-white/90 font-mono text-xs text-[#64748b] shadow-[0_2px_10px_rgba(15,23,42,0.03)] dark:border-white/[0.18] dark:bg-[#181b22]/85 dark:text-[#94a3b8]" :style="{ aspectRatio: size.replace('x', '/') }">
              {{ busy ? '正在生成，请保持页面打开' : size }}
            </div>
          </div>
        </div>
        <ul v-if="pictures.length" class="grid grid-cols-2 gap-3 sm:grid-cols-3 xl:grid-cols-4" aria-label="本次画布图片">
          <li v-for="picture in pictures" :key="picture.url" class="min-w-0">
            <button type="button" class="block w-full rounded-xl border-2 p-1 transition-colors" :class="selected === picture ? 'border-[#1677ff] dark:border-[#60a5fa]' : 'border-transparent'" :aria-pressed="selected === picture" @click="selected = picture">
              <img class="aspect-square w-full rounded-lg bg-[#f7f8fa] object-contain dark:bg-[#13161c]" loading="lazy" :src="picture.url" :alt="picture.name" />
            </button>
            <div class="mt-1 flex justify-around text-sm">
              <a class="font-medium text-[#1677ff] hover:underline dark:text-[#60a5fa]" :href="picture.url" :download="picture.name">下载</a>
              <button type="button" :disabled="busy" @click="edit(picture)">改图</button>
              <button type="button" :disabled="busy" class="text-[#64748b] dark:text-[#94a3b8]" @click="remove(picture)">移除</button>
            </div>
          </li>
        </ul>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, shallowRef } from 'vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import ImageDailyUsage from './ImageDailyUsage.vue'
import apiClient from '@/api/client'

const models = [
  ['gpt-image-2.6-sunburst', '精细'],
  ['gpt-image-2.6-flare', '快速'],
  ['gpt-image-2.5-sunburst', '精细'],
  ['gpt-image-2.5-flare', '快速'],
  ['gpt-image-2', '日常']
] as const
const sizes = [
  ['1024x1024', '1K 方形'], ['1536x1024', '横向 3:2'], ['1024x1536', '纵向 2:3'],
  ['2048x2048', '2K 方形'], ['2048x1152', '2K 横向'], ['1152x2048', '2K 纵向'],
  ['3840x2160', '4K 横向'], ['2160x3840', '4K 纵向']
]
const model = ref<string>(models[0][0])
const size = ref('1024x1024')
const quality = ref('high')
const prompt = ref('')
const busy = ref(false)
const error = ref('')
type Source = { blob: Blob; url: string; name: string }
type Picture = Source & { dimensions: string }
const modes = ['文字生图', '图片改图'] as const
const currentMode = ref<typeof modes[number]>('文字生图')
const editing = computed(() => currentMode.value === '图片改图')
const source = shallowRef<Source>()
const pictures = shallowRef<Picture[]>([])
const selected = shallowRef<Picture>()
const count = ref(1)
const progress = ref(0)
let controller: AbortController | undefined
let serial = 0

function clearSource() {
  if (source.value) URL.revokeObjectURL(source.value.url)
  source.value = undefined
}

function setSource(blob: Blob, name: string) {
  clearSource()
  source.value = { blob, name, url: URL.createObjectURL(blob) }
  error.value = ''
}

function upload(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  if (!['image/png', 'image/jpeg', 'image/webp'].includes(file.type) || !file.size || file.size > 20 * 1024 * 1024) {
    error.value = '请选择不超过 20 MB 的 PNG、JPG 或 WebP 图片。'
    return
  }
  setSource(file, file.name)
}

function edit(picture: Picture) {
  currentMode.value = '图片改图'
  selected.value = picture
  setSource(picture.blob, picture.name)
  prompt.value = ''
  count.value = 1
}

function remove(picture: Picture) {
  if (source.value?.blob === picture.blob) clearSource()
  pictures.value = pictures.value.filter(item => item !== picture)
  if (selected.value === picture) selected.value = pictures.value[0]
  URL.revokeObjectURL(picture.url)
}

async function requestPicture(signal: AbortSignal) {
  const fields = { model: model.value, prompt: prompt.value.trim(), size: size.value, quality: quality.value, output_format: 'png', response_format: 'b64_json' }
  const config = { signal, timeout: 600000 }
  if (!editing.value) return apiClient.post('/image-studio/images/generations', fields, config)
  const form = new FormData()
  for (const [name, value] of Object.entries(fields)) form.append(name, value)
  form.append('image', source.value!.blob, 'source.' + source.value!.blob.type.split('/')[1])
  return apiClient.post('/image-studio/images/edits', form, { ...config, headers: { 'Content-Type': 'multipart/form-data' } })
}

async function addPicture(encoded: string, signal: AbortSignal) {
  const bytes = Uint8Array.from(atob(encoded), char => char.charCodeAt(0))
  const blob = new Blob([bytes], { type: 'image/png' })
  const url = URL.createObjectURL(blob)
  const image = new Image()
  try {
    image.src = url
    await image.decode()
    if (signal.aborted) return
    const dimensions = image.naturalWidth + ' × ' + image.naturalHeight
    const picture = { blob, url, dimensions, name: 'studio-' + Date.now() + '-' + (++serial) + '.png' }
    pictures.value = [picture, ...pictures.value]
    selected.value = picture
  } finally {
    if (selected.value?.url !== url) URL.revokeObjectURL(url)
  }
}

async function generate() {
  if (busy.value || !prompt.value.trim() || (editing.value && !source.value)) return
  controller = new AbortController()
  const { signal } = controller
  busy.value = true
  error.value = ''
  try {
    for (let n = 1; n <= count.value && !signal.aborted; n++) {
      progress.value = n
      const response = await requestPicture(signal)
      if (signal.aborted) return
      const results = response.data?.data
      if (!Array.isArray(results) || !results.length) throw new Error('Missing image')
      for (const result of results) {
        if (signal.aborted) return
        if (!result.b64_json) throw new Error('Missing image')
        await addPicture(result.b64_json, signal)
      }
    }
  } catch (cause) {
    if (signal.aborted) return
    const status = (cause as { status?: number })?.status
    if (status === 403) error.value = '当前用户没有可用的生图权限，请联系管理员检查分组和额度。'
    else if (status === 402) error.value = '可用额度不足，请检查余额或订阅。'
    else if (status === 413) error.value = '图片过大，请选择 20 MB 以内的图片。'
    else if (status === 400 && editing.value) error.value = '请检查原图格式、尺寸或修改要求。'
    else if (status === 429) error.value = '画布繁忙，请稍后重试。'
    else if (status === 503) error.value = '当前没有可用的生图渠道，请稍后重试或联系管理员。'
    else error.value = '生成中断，请核对用量记录后再重试。'
  } finally {
    if (controller?.signal === signal) busy.value = false
  }
}

function dispose() {
  controller?.abort()
  busy.value = false
  clearSource()
  for (const picture of pictures.value) URL.revokeObjectURL(picture.url)
  pictures.value = []
  selected.value = undefined
}

onMounted(() => window.addEventListener('pagehide', dispose))
onBeforeUnmount(() => {
  window.removeEventListener('pagehide', dispose)
  dispose()
})
</script>

<style scoped>
.mode { padding: .5rem; font-size: .875rem; }
label { display: grid; gap: 0.45rem; font-size: 0.8125rem; font-weight: 500; color: var(--signal-text, #1f2329); }
.stage { background-image: radial-gradient(rgba(0, 0, 0, 0.08) 1px, transparent 1px); background-size: 18px 18px; }
:global(.dark) .stage { background-image: radial-gradient(rgba(255, 255, 255, 0.08) 1px, transparent 1px); }
</style>

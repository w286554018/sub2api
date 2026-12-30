<template>
  <canvas ref="scene" width="672" height="312" class="new-year-scene" aria-hidden="true"></canvas>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'

const scene = ref<HTMLCanvasElement>()
onMounted(() => {
  const ctx = scene.value?.getContext('2d')
  if (ctx) drawVillage(ctx)
})

function drawVillage(ctx: CanvasRenderingContext2D) {
  ctx.scale(3, 3)
  const sky = ctx.createLinearGradient(0, 0, 0, 104)
  sky.addColorStop(0, '#082f36')
  sky.addColorStop(1, '#328579')
  ctx.fillStyle = sky
  ctx.fillRect(0, 0, 224, 104)
  function dot(x: number, y: number, r: number, color: string) {
    ctx.fillStyle = color
    ctx.beginPath()
    ctx.arc(x, y, r, 0, Math.PI * 2)
    ctx.fill()
  }
  function shape(path: string, color: string) {
    ctx.fillStyle = color
    ctx.fill(new Path2D(path))
  }
  const snow = '#fffae7'
  const gold = '#ffdb84'
  ctx.shadowColor = '#ffdf95'
  ctx.shadowBlur = 38
  dot(155, 27, 12, '#fff0bb')
  ctx.shadowBlur = 0
  for (const [x, y, size, color] of [[53, 26, 22, gold], [92, 16, 12, '#ff9b75'], [195, 39, 14, gold]] as const) {
    ctx.save()
    ctx.translate(x, y)
    for (let i = 0; i < 18; i++) {
      ctx.rotate(Math.PI / 9)
      const radius = size * (i % 2 ? .68 : 1)
      ctx.fillStyle = color
      ctx.fillRect(0, 4, .7, radius - 6)
      dot(0, radius, .9, color)
    }
    ctx.restore()
  }
  shape('M0 55 Q25 37 56 54 T123 49 T189 54 L224 37 V86 H0Z', '#418c83')
  shape('M0 46 Q25 46 72 63 T142 59 T224 55 V90 H0Z', '#20645e')
  for (let i = 0; i < 80; i++) dot((i * 83) % 224, (i * 43) % 75, i % 4 ? .55 : 1, '#fff8ddbc')
  shape('M0 78 Q31 68 94 82 T224 69 V104 H0Z', '#c5e2d9')
  for (const [x, y, size] of [[6, 86, 1.2], [25, 77, .77], [68, 83, .7], [113, 82, 1.3], [134, 81, .68], [195, 78, .8], [217, 87, 1.36]]) {
    ctx.save()
    ctx.translate(x, y)
    ctx.scale(size, size)
    for (let level = 0; level < 3; level++) {
      ctx.translate(0, -9)
      ctx.scale(.82, 1)
      shape('M-17 8 L0 -20 L17 8Z', '#09473e')
      shape('M-12 0 L0 -20 L12 0 L0 -6Z', '#dfefe4')
    }
    ctx.restore()
  }
  for (const [x, y, size] of [[48, 83, 1], [85, 85, .7], [165, 83, 1.1]]) {
    ctx.save()
    ctx.translate(x, y)
    ctx.scale(size, size)
    shape('M-14 0 V-18 L0 -28 L14 -18 V0Z', '#b84a35')
    shape('M-21 -13 Q-9 -21 0 -32 Q9 -21 21 -13 L0 -18Z', '#572e2c')
    shape('M-22 -16 Q-9 -23 0 -34 Q9 -23 22 -16 Q9 -17 0 -26 Q-9 -17 -22 -16', snow)
    ctx.fillStyle = gold
    ctx.fillRect(-3, -12, 6, 12)
    for (const side of [-1, 1]) {
      ctx.fillRect(side * 9 - 2, -11, 4, 5)
      dot(side * 16, -10, 2.8, '#ff6941')
      dot(side * 16, -10, 1.6, gold)
    }
    ctx.restore()
  }
  shape('M0 84 Q43 76 107 88 T224 80 V104 H0Z', snow)
  shape('M135 82 Q100 88 144 94 T93 104 H153 Q189 96 148 92 T135 82', '#99cec5')
}
</script>

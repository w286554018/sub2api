<template>
  <canvas ref="landscape" width="2800" height="144" aria-hidden="true" class="ink-landscape"></canvas>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'

const landscape = ref<HTMLCanvasElement>()
onMounted(() => {
  const ctx = landscape.value?.getContext('2d')
  if (!ctx) return
  ctx.scale(2, 2)
  ctx.fillStyle = '#dc6246'
  ctx.beginPath()
  ctx.arc(975, 30, 15, 0, Math.PI * 2)
  ctx.fill()

  // 用不同深浅的山脊叠出雾气，保留标题和操作区的留白。
  const ridges = [
    [62, 66, 60, 44, 49, 29, 46, 32, 51, 55, 64, 65, 61, 65, 61, 50, 38, 18, 39, 30, 49, 54, 63, 66, 68, 69, 65, 56, 51],
    [69, 70, 63, 60, 48, 56, 38, 53, 45, 54, 61, 68, 70, 72, 64, 60, 47, 40, 53, 44, 31, 45, 51, 61, 67, 72, 70, 66, 61],
    [72, 72, 71, 65, 61, 53, 42, 37, 58, 63, 69, 71, 72, 72, 71, 68, 61, 50, 42, 57, 53, 49, 60, 68, 72, 72, 72, 71, 68]
  ]
  ridges.forEach((heights, layer) => {
    const wash = ctx.createLinearGradient(0, 24 + layer * 8, 0, 74)
    wash.addColorStop(0, ['#88aaad99', '#538c8a90', '#175e61aa'][layer])
    wash.addColorStop(1, '#74a89b08')
    ctx.fillStyle = wash
    ctx.beginPath()
    ctx.moveTo(0, 72)
    for (let x = 0; x < 1400; x++) {
      const i = Math.floor(x / 50)
      const y = heights[i] + (heights[i + 1] - heights[i]) * (x % 50) / 50
      const grain = Math.sin(x * .14 + layer) * 2 + Math.sin(x * .45) + Math.cos(x * 1.4) * .65
      ctx.lineTo(x, y + grain)
    }
    ctx.lineTo(1400, 72)
    ctx.fill()
  })
  ctx.strokeStyle = '#46615b'
  ctx.lineCap = 'round'
  for (const [x, y, size] of [[371, 19, 1], [389, 13, .65], [400, 23, .55], [936, 13, .7], [952, 18, .45]]) {
    ctx.save()
    ctx.translate(x, y)
    ctx.scale(size, size)
    ctx.lineWidth = 1.4
    ctx.stroke(new Path2D('M-7 -3 Q-2 -3 0 1 Q2 -4 7 -5'))
    ctx.restore()
  }
})
</script>

<style scoped>
.ink-landscape {
  position: absolute;
  z-index: -1;
  left: 50%;
  transform: translateX(-50%);
  width: 1120px;
  max-width: none;
  height: 100%;
  pointer-events: none;
  opacity: .68;
}
@media (max-width: 1279px) { .ink-landscape { display: none; } }
</style>

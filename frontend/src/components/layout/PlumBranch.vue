<template>
  <canvas ref="branch" class="plum-branch" aria-hidden="true" width="360" height="132"></canvas>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'

const branch = ref<HTMLCanvasElement>()
onMounted(() => {
  const ctx = branch.value?.getContext('2d')
  if (!ctx) return
  ctx.scale(3, 3)
  ctx.fillStyle = '#664335'
  ctx.fill(new Path2D('M121 6L100 16 87 16 68 27 48 27 33 34 48 25 68 24 84 14 98 13 121 1Z'))
  ctx.strokeStyle = '#7e5340'
  ctx.stroke(new Path2D('M92 15L74 9 55 12 40 7 M79 10L73 3 M64 25L47 18 29 19 19 15 M38 31L22 30 8 38 M105 12L95 28 77 36 M94 29L102 37'))
  for (const [x, y, size] of [[105, 12, 7], [95, 27, 5], [85, 16, 4], [72, 9, 5], [65, 25, 7], [49, 18, 4], [37, 31, 5], [23, 17, 2], [14, 35, 2], [78, 36, 2], [51, 11, 2]]) {
    ctx.save()
    ctx.translate(x, y)
    ctx.rotate(x)
    for (let petal = 0; petal < 5; petal++) {
      ctx.rotate(Math.PI * 2 / 5)
      ctx.fillStyle = petal % 2 ? '#c42235dd' : '#ea584bdd'
      ctx.beginPath()
      ctx.ellipse(0, size * .57, size * .43, size * .53, 0, 0, Math.PI * 2)
      ctx.fill()
    }
    ctx.fillStyle = '#ffda8e'
    ctx.beginPath()
    ctx.arc(0, 0, size * .26, 0, Math.PI * 2)
    ctx.fill()
    ctx.restore()
  }
})
</script>

<style scoped>
.plum-branch { display: none; pointer-events: none; }
</style>

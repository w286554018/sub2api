<template>
  <div ref="root" class="relative">
    <Select v-bind="$attrs" :model-value="modelValue" :options="options" :disabled="disabled" :error="attempted && !hasValue" @update:model-value="emit('update:modelValue', $event)" />
    <input
      v-if="required"
      type="text"
      class="pointer-events-none absolute bottom-0 left-0 h-px w-px opacity-0"
      tabindex="-1"
      aria-hidden="true"
      data-qq-select-validity
      required
      :disabled="disabled"
      :value="hasValue ? '1' : ''"
      @invalid="attempted = true"
      @focus="root?.querySelector('button')?.focus()"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'

defineOptions({ inheritAttrs: false })
const props = withDefaults(defineProps<{
  modelValue: string | number | undefined
  options: SelectOption[]
  required?: boolean
  disabled?: boolean
}>(), { required: true, disabled: false })
const emit = defineEmits<{ 'update:modelValue': [value: string | number] }>()
const root = ref<HTMLElement>()
const attempted = ref(false)
// A button-backed Select does not participate in native form constraint validation.
const hasValue = computed(() => !!props.modelValue && props.options.some(option => option.value === props.modelValue))
</script>

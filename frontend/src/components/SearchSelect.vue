<script setup>
import { computed, ref } from 'vue';

defineOptions({ inheritAttrs: false });
const props = defineProps({
  modelValue: { type: [Number, String], default: '' },
  options: { type: Array, required: true },
  placeholder: { type: String, default: 'Type to search…' },
});
const emit = defineEmits(['update:modelValue']);
const open = ref(false);
const query = ref('');
const index = ref(0);

const label = (o) => (o.code ? `${o.code} · ${o.name}` : o.name);
const selected = computed(() => props.options.find((o) => o.id === props.modelValue));
const matches = computed(() => props.options.filter((o) => label(o).toLowerCase().includes(query.value.toLowerCase())));

function show() {
  open.value = true;
  query.value = '';
  index.value = 0;
}
function pick(option) {
  if (!option) return;
  emit('update:modelValue', option.id);
  open.value = false;
}
function move(step) {
  index.value = Math.max(0, Math.min(matches.value.length - 1, index.value + step));
}
</script>

<template>
  <div class="relative">
    <input v-bind="$attrs" class="box-border w-full rounded-lg border border-solid border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100"
      :value="open ? query : selected ? label(selected) : ''" :placeholder="placeholder"
      @focus="show" @blur="open = false" @input="query = $event.target.value; open = true; index = 0"
      @keydown.down.prevent="move(1)" @keydown.up.prevent="move(-1)" @keydown.enter.prevent="pick(matches[index])" @keydown.esc="open = false" />
    <ul v-if="open" class="absolute z-20 m-0 mt-1 max-h-56 w-full list-none overflow-y-auto rounded-lg border border-solid border-slate-200 bg-white p-1 shadow-lg dark:border-slate-700 dark:bg-slate-800">
      <li v-for="(o, i) in matches" :key="o.id" class="cursor-pointer rounded-md px-3 py-2 text-sm" :class="i === index ? 'bg-indigo-600 text-white' : ''" @mouseenter="index = i" @mousedown.prevent="pick(o)">{{ label(o) }}</li>
      <li v-if="!matches.length" class="px-3 py-2 text-sm text-slate-500">No results found.</li>
    </ul>
  </div>
</template>

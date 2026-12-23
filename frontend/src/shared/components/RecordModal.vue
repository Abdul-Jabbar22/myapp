<script setup lang="ts">
import SearchSelect from './SearchSelect.vue';
import { reactive, watch } from 'vue';
import type { Field, ModuleConfig, Row, SelectOption } from '@/shared/types';

const props = defineProps<{
  config: ModuleConfig;
  modelValue: Row;
  editing: Row | null;
  // Named option lists for select fields that use a string source, e.g. { roles: [{ value, label }] }.
  optionSources?: Record<string, SelectOption[]>;
}>();
const emit = defineEmits(['close', 'submit']);

// Local copy so the parent state is only changed when the form is submitted.
const local = reactive<Row>({ ...props.modelValue });
watch(() => props.modelValue, (v) => {
  for (const k of Object.keys(local)) delete local[k];
  Object.assign(local, v);
});

function optionsFor(field: Field): SelectOption[] {
  const source = field[3];
  if (typeof source === 'string') return props.optionSources?.[source] || [];
  return (Array.isArray(source) ? source : []).map((x) => ({ value: x, label: x }));
}
</script>

<template>
  <div class="modal-backdrop" @click.self="emit('close')">
    <div class="modal">
      <div class="modal-head">
        <div>
          <h2>{{ editing ? 'Edit' : 'New' }} {{ config.singular }}</h2>
          <p>Enter the information below.</p>
        </div>
        <button class="close-btn" @click="emit('close')">×</button>
      </div>
      <form @submit.prevent="emit('submit', { ...local })">
        <div class="form-grid">
          <div v-for="field in config.fields" :key="field[0]" :class="['form-field', { wide: field[2] === 'textarea' }]">
            <label>{{ field[1] }} <i v-if="field[3] === true">*</i></label>
            <SearchSelect v-if="field[2] === 'select'" v-model="local[field[0]]" :options="optionsFor(field).map((o) => ({ id: o.value, name: o.label }))" :placeholder="'Search ' + field[1]" required />
            <textarea v-else-if="field[2] === 'textarea'" v-model="local[field[0]]" rows="3"></textarea>
            <input
              v-else
              v-model="local[field[0]]"
              :type="field[2]"
              :required="field[3] === true"
              :step="field[2] === 'number' ? 'any' : undefined"
              :placeholder="field[1]"
            />
          </div>
        </div>
        <slot name="extra" :editing="editing" />
        <div class="modal-actions">
          <button type="button" class="btn btn-secondary" @click="emit('close')">Cancel</button>
          <button type="submit" class="btn btn-primary">{{ editing ? 'Save changes' : 'Create record' }}</button>
        </div>
      </form>
    </div>
  </div>
</template>

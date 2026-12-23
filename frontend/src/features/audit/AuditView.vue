<script setup lang="ts">
import config from './config';
import CrudPage from '@/shared/components/CrudPage.vue';
import { useCrud } from '@/shared/composables/useCrud';

const crud = useCrud(config);
</script>

<template>
  <CrudPage :config="config" :crud="crud" read-only />
</template>

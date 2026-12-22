<script setup>
import config from './config';
import CrudPage from '../../components/CrudPage.vue';
import { useCrud } from '../../composables/useCrud';

const crud = useCrud(config);
</script>

<template>
  <CrudPage :config="config" :crud="crud" read-only />
</template>

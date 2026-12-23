<script setup lang="ts">
import { ref, watch } from 'vue';
import type { Receipt } from '@/shared/types';
import { jsPDF } from 'jspdf';
import autoTable from 'jspdf-autotable';
import { api } from '@/shared/api/api';
import { useProfile } from '@/shared/composables/useProfile';

const { profile } = useProfile();

// receipt: { title, number, date, info: [[label, value]], head: [], rows: [[]], total }
const props = defineProps<{ receipt: Receipt | null }>();
const emit = defineEmits(['close']);
const message = ref('');
watch(() => props.receipt, () => { message.value = ''; });

async function savePdf() {
  const r = props.receipt;
  if (!r) return;
  try {
    const doc = new jsPDF({ format: 'a5', unit: 'mm' });
    doc.setFontSize(16);
    doc.text(profile.business_name || 'MyERP', 12, 14);
    if (profile.business_logo) doc.addImage(profile.business_logo, 'PNG', doc.internal.pageSize.getWidth() - 30, 6, 18, 18);
    doc.setFontSize(8);
    doc.text([profile.business_address, profile.business_phone].filter(Boolean).join(' · '), 12, 18);
    doc.setFontSize(11);
    doc.text(`${r.title} ${r.number}`, 12, 22);
    doc.setFontSize(9);
    [['Date', r.date], ...r.info].forEach(([k, v], i) => doc.text(`${k}: ${v}`, 12, 29 + i * 5));
    autoTable(doc, { startY: 34 + r.info.length * 5, head: [r.head], body: r.rows, margin: { left: 12, right: 12 }, styles: { fontSize: 8 }, headStyles: { fillColor: [79, 70, 229] } });
    doc.setFontSize(12);
    doc.text(`Total: ${r.total}`, doc.internal.pageSize.getWidth() - 12, (doc as jsPDF & { lastAutoTable: { finalY: number } }).lastAutoTable.finalY + 8, { align: 'right' });
    const path = await api.saveReceiptPDF(r.number, doc.output('datauristring').split(',')[1]);
    message.value = `Saved: ${path}`;
  } catch (e) {
    message.value = String(e);
  }
}
</script>

<template>
  <div v-if="receipt" class="fixed inset-0 z-50 grid place-items-center bg-black/50 p-4">
    <div class="max-h-[90vh] w-full max-w-md overflow-y-auto rounded-2xl bg-white p-5 text-sm text-slate-900">
      <img v-if="profile.business_logo" :src="profile.business_logo" alt="" class="float-right h-14 w-14 object-contain" />
      <b class="text-base">{{ profile.business_name || 'MyERP' }}</b>
      <p class="m-0 text-xs text-slate-500">{{ profile.business_address }} {{ profile.business_phone }}</p>
      <h3 class="m-0 text-lg">{{ receipt.title }}</h3>
      <p class="text-slate-500">{{ receipt.number }} · {{ receipt.date }}</p>
      <p v-for="[k, v] in receipt.info" :key="k" class="m-0"><b>{{ k }}:</b> {{ v }}</p>
      <table class="mt-3 w-full text-left">
        <thead><tr><th v-for="h in receipt.head" :key="h">{{ h }}</th></tr></thead>
        <tbody><tr v-for="(row, i) in receipt.rows" :key="i"><td v-for="(cell, j) in row" :key="j">{{ cell }}</td></tr></tbody>
      </table>
      <p class="text-right text-lg font-bold">Total: {{ receipt.total }}</p>
      <p v-if="message" class="break-all text-xs text-slate-500">{{ message }}</p>
      <div class="flex justify-end gap-2">
        <button type="button" class="btn btn-secondary" @click="emit('close')">Close</button>
        <button type="button" class="btn btn-primary" @click="savePdf">Save &amp; Open PDF</button>
      </div>
    </div>
  </div>
</template>

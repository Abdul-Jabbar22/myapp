<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import type { Receipt, Row } from '@/shared/types';
import ReceiptModal from '@/shared/components/ReceiptModal.vue';
import SearchSelect from '@/shared/components/SearchSelect.vue';
import { api } from '@/shared/api/api';
import { money } from '@/shared/utils/format';

const today = new Date().toLocaleDateString('en-CA');
const form = reactive({ kind: 'Receipt', date: today, account: '', cash: '', amount: '', memo: '' });
const accounts = ref<Row[]>([]);
const vouchers = ref<Row[]>([]);
const search = ref('');
const listCard = ref<HTMLElement | null>(null);
const message = ref('');
const failed = ref(false);
const saving = ref(false);

const filtered = computed(() => vouchers.value.filter((v) => [v.no, v.date, v.debit, v.credit, v.memo, v.amount].join(' ').toLowerCase().includes(search.value.toLowerCase())));

const receipt = ref<Receipt | null>(null);

function showReceipt(v: Row) {
  receipt.value = {
    title: v.no.startsWith('RV') ? 'Receipt Voucher' : 'Payment Voucher', number: v.no, date: v.date,
    info: [['Narration', v.memo || '-']],
    head: ['Debit account', 'Credit account', 'Amount'],
    rows: [[v.debit, v.credit, v.amount.toFixed(2)]],
    total: v.amount.toFixed(2),
  };
}

async function load() {
  accounts.value = await api.listRecords('accounts');
  vouchers.value = await api.listVouchers();
}

async function save() {
  message.value = '';
  failed.value = false;
  saving.value = true;
  try {
    if (!form.account || !form.cash) throw new Error('Select both accounts');
    await api.postVoucher(form.kind, form.date, form.memo, Number(form.account), Number(form.cash), Number(form.amount));
    Object.assign(form, { date: today, account: '', cash: '', amount: '', memo: '' });
    (document.activeElement as HTMLElement | null)?.blur();
    message.value = 'Voucher posted.';
    search.value = '';
    await load();
    if (vouchers.value.length) showReceipt(vouchers.value[0]);
    listCard.value?.scrollIntoView({ behavior: 'smooth' });
  } catch (e) {
    failed.value = true;
    message.value = String(e);
  } finally {
    saving.value = false;
  }
}

onMounted(() => load().catch((e) => { failed.value = true; message.value = String(e); }));

const card = 'rounded-2xl border border-solid border-slate-200 bg-white p-5 shadow-sm dark:border-slate-700 dark:bg-slate-800';
const field = 'box-border w-full rounded-lg border border-solid border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100';
const label = 'grid gap-1 text-xs font-semibold uppercase tracking-wide text-slate-500';
</script>

<template>
  <div class="grid gap-4 text-slate-800 dark:text-slate-100">
    <ReceiptModal :receipt="receipt" @close="receipt = null" />
    <form :class="card" class="grid gap-4 md:grid-cols-2" @submit.prevent="save">
      <div class="flex gap-2 md:col-span-2">
        <button v-for="k in ['Receipt', 'Payment']" :key="k" type="button" class="cursor-pointer rounded-lg border border-solid px-5 py-2 font-semibold" :class="form.kind === k ? 'border-indigo-600 bg-indigo-600 text-white' : 'border-slate-300 bg-transparent text-inherit dark:border-slate-600'" @click="form.kind = k">{{ k }} Voucher</button>
      </div>
      <div :class="label">{{ form.kind === 'Receipt' ? 'Received from' : 'Paid to' }}<SearchSelect v-model="form.account" :options="accounts" placeholder="Search any account" /></div>
      <div :class="label">{{ form.kind === 'Receipt' ? 'Deposit to' : 'Paid from' }}<SearchSelect v-model="form.cash" :options="accounts" placeholder="Search any account" /></div>
      <label :class="label">Date<input v-model="form.date" type="date" :class="field" required /></label>
      <label :class="label">Amount<input v-model="form.amount" type="number" min="0.01" step="0.01" :class="field" class="text-right text-lg font-bold" required /></label>
      <label :class="label" class="md:col-span-2">Narration<input v-model="form.memo" :class="field" placeholder="Reason or reference" /></label>
      <div class="flex items-center justify-between gap-3 md:col-span-2">
        <span class="text-sm" :class="failed ? 'text-rose-600' : 'text-emerald-600'">{{ message }}</span>
        <button class="btn btn-primary" :disabled="saving">{{ saving ? 'Posting…' : 'Post Voucher' }}</button>
      </div>
    </form>

    <div ref="listCard" :class="card" class="overflow-x-auto">
      <input v-model="search" :class="field" class="max-w-sm" placeholder="Search vouchers (number, account, date, amount)" />
      <table class="mt-3 w-full text-left text-sm">
        <thead><tr><th>Voucher</th><th>Date</th><th>Debit account</th><th>Credit account</th><th>Narration</th><th class="text-right">Amount</th><th></th></tr></thead>
        <tbody>
          <tr v-for="v in filtered" :key="v.no"><td class="font-semibold">{{ v.no }}</td><td>{{ v.date }}</td><td>{{ v.debit }}</td><td>{{ v.credit }}</td><td>{{ v.memo }}</td><td class="text-right">{{ money(v.amount) }}</td><td><button type="button" class="btn btn-secondary" @click="showReceipt(v)">Receipt</button></td></tr>
        </tbody>
      </table>
      <p v-if="!filtered.length" class="text-center text-sm text-slate-500">No vouchers found.</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import type { Row } from '@/shared/types';
import SearchSelect from '@/shared/components/SearchSelect.vue';
import { api } from '@/shared/api/api';
import { money } from '@/shared/utils/format';

const props = defineProps<{ mode: 'grn' | 'returns' | 'journals' | 'vouchers' | 'ledger' | 'profit_loss' | 'balance_sheet' }>();
const today = new Date().toLocaleDateString('en-CA');
const form = reactive({ date: today, from: today.slice(0, 8) + '01', to: today, memo: '', kind: 'Receipt', account: '', cash: '', amount: 0, supplier: '', invoice: '', product: '', quantity: 1, rate: 0 });
const lines = ref<{ account_id: number | string; debit: number; credit: number }[]>([{ account_id: '', debit: 0, credit: 0 }, { account_id: '', debit: 0, credit: 0 }]);
const items = ref<{ product_id: number; quantity: number; rate: number }[]>([]);
const accounts = ref<Row[]>([]);
const suppliers = ref<Row[]>([]);
const products = ref<Row[]>([]);
const rows = ref<Row[]>([]);
const message = ref('');
const isReport = computed(() => ['ledger', 'profit_loss', 'balance_sheet'].includes(props.mode));

async function run(action: () => Promise<unknown>, done?: string) {
  message.value = '';
  try {
    await action();
    message.value = done || '';
  } catch (e) {
    message.value = String(e);
  }
}

const loadReport = () => run(async () => {
  rows.value = await api.report(props.mode, form.from, form.to, Number(form.account || 0));
});

function addItem() {
  if (!form.product) return;
  items.value.push({ product_id: Number(form.product), quantity: Number(form.quantity), rate: Number(form.rate) });
}

const productName = (id: number) => products.value.find((p) => Number(p.id) === id)?.name;

const search = ref('');
const journal = ref<Row[]>([]);
// Lines are grouped so each entry shows its debit and credit sides together.
const entries = computed(() => {
  const map = new Map<string, { no: string; date: string; memo: string; lines: Row[] }>();
  for (const l of journal.value) {
    if (!map.has(l.no)) map.set(l.no, { no: l.no, date: l.date, memo: l.memo, lines: [] });
    map.get(l.no)!.lines.push(l);
  }
  const q = search.value.toLowerCase();
  return [...map.values()].filter((e) => [e.no, e.date, e.memo, ...e.lines.map((l) => l.account)].join(' ').toLowerCase().includes(q));
});
async function loadJournal() {
  journal.value = await api.listJournalLines();
}

const save = () => run(async () => {
  if (props.mode === 'vouchers') await api.postVoucher(form.kind, form.date, form.memo, Number(form.account), Number(form.cash), Number(form.amount));
  if (props.mode === 'journals') await api.postJournal(form.date, form.memo, lines.value.map((l) => ({ account_id: Number(l.account_id), debit: Number(l.debit), credit: Number(l.credit) })));
  if (props.mode === 'grn') {
    await api.postGRN(Number(form.supplier), form.date, form.memo, items.value);
    items.value = [];
  }
  if (props.mode === 'returns') await api.postReturn(form.invoice.trim(), Number(form.product), Number(form.quantity), form.date, form.memo);
  Object.assign(form, { date: today, memo: '', account: '', cash: '', amount: 0, supplier: '', invoice: '', product: '', quantity: 1, rate: 0 });
  lines.value = [{ account_id: '', debit: 0, credit: 0 }, { account_id: '', debit: 0, credit: 0 }];
  (document.activeElement as HTMLElement | null)?.blur();
  if (props.mode === 'journals') await loadJournal();
}, 'Posted successfully.');

onMounted(() => run(async () => {
  if (props.mode === 'journals') await loadJournal();
  if (['vouchers', 'journals', 'ledger'].includes(props.mode)) accounts.value = await api.listRecords('accounts');
  if (props.mode === 'grn') suppliers.value = await api.listRecords('suppliers');
  if (['grn', 'returns'].includes(props.mode)) products.value = await api.listRecords('products');
  if (props.mode === 'profit_loss' || props.mode === 'balance_sheet') await loadReport();
}));

const field = 'box-border w-full rounded-lg border border-solid border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100';
const button = 'cursor-pointer rounded-lg border-0 bg-indigo-600 px-4 py-2 font-semibold text-white hover:bg-indigo-500';
</script>

<template>
  <div class="rounded-2xl border border-solid border-slate-200 bg-white p-5 text-slate-800 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-100">
    <div v-if="message" class="mb-3 rounded-lg bg-indigo-100 px-3 py-2 text-sm text-indigo-900">{{ message }}</div>

    <form v-if="isReport" class="flex flex-wrap items-end gap-3" @submit.prevent="loadReport">
      <div v-if="mode === 'ledger'">Account<SearchSelect v-model="form.account" :options="accounts" required /></div>
      <label v-if="mode !== 'balance_sheet'">From<input v-model="form.from" type="date" :class="field" /></label>
      <label>To<input v-model="form.to" type="date" :class="field" /></label>
      <button :class="button">Show report</button>
    </form>

    <form v-else class="grid max-w-2xl gap-3" @submit.prevent="save">
      <label>Date<input v-model="form.date" type="date" :class="field" required /></label>

      <template v-if="mode === 'vouchers'">
        <div>Type<SearchSelect v-model="form.kind" :options="[{ id: 'Receipt', name: 'Receipt' }, { id: 'Payment', name: 'Payment' }]" /></div>
        <div>Customer, supplier or other account<SearchSelect v-model="form.account" :options="accounts" required /></div>
        <div>Cash or bank account<SearchSelect v-model="form.cash" :options="accounts.filter((x) => String(x.code).startsWith('13'))" required /></div>
        <label>Amount<input v-model.number="form.amount" type="number" min="0.01" step="0.01" :class="field" required /></label>
      </template>

      <template v-if="mode === 'journals'">
        <div v-for="(l, i) in lines" :key="i" class="grid grid-cols-[2fr_1fr_1fr] gap-2">
          <SearchSelect v-model="l.account_id" :options="accounts" required aria-label="Account" />
          <input v-model.number="l.debit" type="number" min="0" step="0.01" :class="field" aria-label="Debit" />
          <input v-model.number="l.credit" type="number" min="0" step="0.01" :class="field" aria-label="Credit" />
        </div>
        <button type="button" :class="button" @click="lines.push({ account_id: '', debit: 0, credit: 0 })">Add line</button>
      </template>

      <div v-if="mode === 'grn'">Supplier<SearchSelect v-model="form.supplier" :options="suppliers" required /></div>
      <label v-if="mode === 'returns'">Invoice number<input v-model="form.invoice" :class="field" required /></label>
      <template v-if="mode === 'grn' || mode === 'returns'">
        <div>Product<SearchSelect v-model="form.product" :options="products" /></div>
        <label>Quantity<input v-model.number="form.quantity" type="number" min="0.001" step="any" :class="field" /></label>
      </template>
      <template v-if="mode === 'grn'">
        <label>Purchase rate<input v-model.number="form.rate" type="number" min="0" step="any" :class="field" /></label>
        <button type="button" :class="button" @click="addItem">Add item</button>
        <div v-for="(it, i) in items" :key="i" class="flex justify-between text-sm">
          <span>{{ productName(it.product_id) }} × {{ it.quantity }} @ {{ money(it.rate) }}</span>
          <button type="button" class="cursor-pointer border-0 bg-transparent text-rose-500" @click="items.splice(i, 1)">Remove</button>
        </div>
      </template>

      <label>Notes<input v-model="form.memo" :class="field" /></label>
      <button :class="button">Post</button>
    </form>

    <div v-if="mode === 'journals'" class="mt-6">
      <input v-model="search" :class="field" class="max-w-sm" placeholder="Search entries (number, date, account)" />
      <div v-for="e in entries" :key="e.no" class="mt-3 overflow-x-auto rounded-xl border border-solid border-slate-200 p-3 dark:border-slate-700">
        <div class="text-sm"><b>{{ e.no }}</b> · {{ e.date }} <span class="text-slate-500">{{ e.memo }}</span></div>
        <table class="mt-1 w-full text-left text-sm">
          <thead><tr><th>Account</th><th class="text-right">Debit</th><th class="text-right">Credit</th></tr></thead>
          <tbody><tr v-for="(l, i) in e.lines" :key="i"><td>{{ l.account }}</td><td class="text-right">{{ l.debit ? money(l.debit) : '' }}</td><td class="text-right">{{ l.credit ? money(l.credit) : '' }}</td></tr></tbody>
        </table>
      </div>
      <p v-if="!entries.length" class="text-center text-sm text-slate-500">No journal entries found.</p>
    </div>

    <table v-if="isReport && rows.length" class="mt-4 w-full text-left text-sm">
      <thead><tr><th>Details</th><th v-if="mode === 'ledger'">Debit</th><th v-if="mode === 'ledger'">Credit</th><th class="text-right">{{ mode === 'ledger' ? 'Balance' : 'Amount' }}</th></tr></thead>
      <tbody>
        <tr v-for="(r, i) in rows" :key="i"><td class="py-1">{{ r.label }}</td><td v-if="mode === 'ledger'">{{ money(r.debit) }}</td><td v-if="mode === 'ledger'">{{ money(r.credit) }}</td><td class="text-right">{{ money(r.balance) }}</td></tr>
      </tbody>
    </table>
  </div>
</template>

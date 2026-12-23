<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import type { Receipt, Row } from '@/shared/types';
import SearchSelect from '@/shared/components/SearchSelect.vue';
import ReceiptModal from '@/shared/components/ReceiptModal.vue';
import { api } from '@/shared/api/api';
import { money } from '@/shared/utils/format';
import { usePOS } from './usePOS';

const pos = reactive(usePOS());
const search = ref('');
const review = ref(false);

const matches = computed(() => {
  const q = search.value.trim().toLowerCase();
  return pos.products.filter((p) => [p.name, p.sku, p.category].join(' ').toLowerCase().includes(q));
});
const customerOptions = computed(() => [{ id: '', name: 'Walk-in customer' }, ...pos.customers.map((c) => ({ id: String(c.id), code: c.code, name: c.name }))]);
const customerName = computed(() => pos.customers.find((c) => String(c.id) === pos.customerId)?.name || 'Walk-in customer');

function add(product: Row) {
  const line = pos.lines.find((l) => Number(l.product_id) === Number(product.id));
  if (line) line.quantity += 1;
  else pos.lines.push({ product_id: product.id, name: product.name, quantity: 1, unit_rate: Number(product.sale_price || 0), discount: 0 });
}

// Enter adds the only or first match, so a barcode or SKU scan goes straight to the cart.
function addFirst() {
  const q = search.value.trim().toLowerCase();
  if (!q) return;
  const product = matches.value.find((p) => String(p.sku).toLowerCase() === q) || matches.value[0];
  if (product) { add(product); search.value = ''; }
}

const receipt = ref<Receipt | null>(null);

async function showReceipt(invoiceNo: string) {
  try {
    const r = await api.saleReceipt(invoiceNo);
    receipt.value = {
      title: 'Sales Receipt', number: r.number, date: r.date,
      info: [['Customer', r.party], ['Payment mode', r.mode]],
      head: ['Item', 'Qty', 'Rate', 'Discount', 'Amount'],
      rows: (r.lines as Row[]).map((l) => [l.name, l.quantity, l.rate.toFixed(2), l.discount.toFixed(2), l.amount.toFixed(2)]),
      total: r.total.toFixed(2),
    };
  } catch (e) {
    pos.error = String(e);
  }
}

async function confirmSale() {
  pos.lastInvoice = '';
  await pos.postSale();
  review.value = false;
  if (pos.lastInvoice) await showReceipt(pos.lastInvoice);
}

onMounted(pos.load);

const card = 'rounded-2xl border border-solid border-slate-200 bg-white shadow-sm dark:border-slate-700 dark:bg-slate-800';
const field = 'box-border w-full rounded-lg border border-solid border-slate-300 bg-white px-3 py-2 text-sm text-slate-900 outline-none focus:border-indigo-500 dark:border-slate-600 dark:bg-slate-900 dark:text-slate-100';
</script>

<template>
  <div class="text-slate-800 dark:text-slate-100">
    <div v-if="pos.error" class="mb-3 rounded-lg bg-rose-100 px-4 py-2 text-sm text-rose-700">{{ pos.error }}</div>

    <div class="grid gap-4 xl:grid-cols-[1fr_420px]">
      <section :class="card" class="p-4">
        <input v-model="search" :class="field" placeholder="Search or scan product (name, SKU, category), then press Enter" autofocus @keydown.enter="addFirst" />
        <div class="mt-4 grid max-h-[60vh] grid-cols-2 content-start gap-3 overflow-y-auto md:grid-cols-3">
          <button v-for="p in matches" :key="p.id" type="button" :disabled="Number(p.stock_qty) <= 0" class="cursor-pointer rounded-xl border border-solid border-slate-200 bg-slate-50 p-3 text-left text-inherit transition hover:border-indigo-500 hover:shadow disabled:cursor-not-allowed disabled:opacity-40 dark:border-slate-700 dark:bg-slate-900" @click="add(p)">
            <span class="block truncate text-sm font-semibold">{{ p.name }}</span>
            <span class="block text-xs text-slate-500">{{ p.sku }} · Stock {{ p.stock_qty }}</span>
            <span class="mt-2 block font-bold text-indigo-600 dark:text-indigo-400">{{ money(p.sale_price) }}</span>
          </button>
          <p v-if="!matches.length" class="col-span-full text-center text-sm text-slate-500">No products found.</p>
        </div>
      </section>

      <aside :class="card" class="flex flex-col gap-3 p-4">
        <SearchSelect v-model="pos.customerId" :options="customerOptions" placeholder="Search customer" />
        <div class="max-h-[38vh] min-h-[120px] overflow-y-auto">
          <p v-if="!pos.lines.length" class="text-center text-sm text-slate-500">Cart is empty.</p>
          <div v-for="(line, i) in pos.lines" :key="line.product_id" class="border-0 border-b border-solid border-slate-200 py-2 dark:border-slate-700">
            <div class="flex items-center justify-between gap-2 text-sm font-semibold">
              <span class="truncate">{{ line.name }}</span>
              <button type="button" class="cursor-pointer border-0 bg-transparent text-rose-500" @click="pos.removeLine(i)">Remove</button>
            </div>
            <div class="mt-1 grid grid-cols-3 gap-2 text-xs text-slate-500">
              <label>Qty<input v-model.number="line.quantity" :class="field" type="number" min="0.001" step="any" /></label>
              <label>Rate<input v-model.number="line.unit_rate" :class="field" type="number" min="0" step="any" /></label>
              <label>Discount<input v-model.number="line.discount" :class="field" type="number" min="0" step="any" /></label>
            </div>
            <div class="mt-1 text-right text-sm font-bold">{{ money(pos.lineTotal(line)) }}</div>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-2">
          <button v-for="m in ['Cash', 'Credit']" :key="m" type="button" class="cursor-pointer rounded-lg border border-solid py-2 font-semibold" :class="pos.paymentMode === m ? 'border-indigo-600 bg-indigo-600 text-white' : 'border-slate-300 bg-transparent text-inherit dark:border-slate-600'" @click="pos.paymentMode = m">{{ m }}</button>
        </div>
        <input v-model="pos.notes" :class="field" placeholder="Sale notes (optional)" />
        <div class="flex justify-between text-sm text-slate-500"><span>Subtotal</span><span>{{ money(pos.subtotal) }}</span></div>
        <div class="flex justify-between text-sm text-slate-500"><span>Discount</span><span>{{ money(pos.discount) }}</span></div>
        <div class="flex items-center justify-between text-lg font-bold"><span>Total</span><span class="text-2xl">{{ money(pos.total) }}</span></div>
        <button type="button" class="cursor-pointer rounded-xl border-0 bg-indigo-600 py-3 font-bold text-white hover:bg-indigo-500 disabled:opacity-40" :disabled="!pos.lines.length" @click="review = true">Review Bill</button>
      </aside>
    </div>

    <ReceiptModal :receipt="receipt" @close="receipt = null" />

    <div v-if="review" class="fixed inset-0 z-50 grid place-items-center bg-black/50 p-4">
      <div :class="card" class="w-full max-w-md p-5">
        <h3 class="m-0 text-lg">Final bill · {{ pos.invoiceNo }}</h3>
        <p class="text-sm text-slate-500">{{ customerName }} · {{ pos.paymentMode }}</p>
        <div class="max-h-60 overflow-y-auto">
          <div v-for="l in pos.lines" :key="l.product_id" class="flex justify-between py-1 text-sm"><span>{{ l.name }} × {{ l.quantity }}</span><span>{{ money(pos.lineTotal(l)) }}</span></div>
        </div>
        <div class="my-3 flex justify-between text-xl font-bold"><span>Total</span><span>{{ money(pos.total) }}</span></div>
        <div v-if="pos.error" class="mb-2 text-sm text-rose-600">{{ pos.error }}</div>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary" @click="review = false">Back</button>
          <button type="button" class="btn btn-primary" :disabled="pos.saving" @click="confirmSale">{{ pos.saving ? 'Saving…' : 'Proceed' }}</button>
        </div>
      </div>
    </div>

    <div :class="card" class="mt-4 overflow-x-auto p-4">
      <b>Recent sales</b>
      <table class="mt-2 w-full text-left text-sm">
        <thead><tr class="text-slate-500"><th>Invoice</th><th>Date</th><th>Total</th><th>Paid</th><th>Status</th><th></th></tr></thead>
        <tbody>
          <tr v-for="r in pos.history" :key="r.id"><td class="py-1">{{ r.invoice_no }}</td><td>{{ r.invoice_date }}</td><td>{{ money(r.total) }}</td><td>{{ money(r.paid) }}</td><td>{{ r.status }}</td><td><button type="button" class="btn btn-secondary" @click="showReceipt(r.invoice_no)">Receipt</button></td></tr>

        </tbody>
      </table>
    </div>
  </div>
</template>

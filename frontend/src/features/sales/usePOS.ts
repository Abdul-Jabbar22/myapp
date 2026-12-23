// State and actions of the POS / Sales screen.
import { computed, ref } from 'vue';
import { api } from '@/shared/api/api';
import type { Row } from '@/shared/types';

export interface CartLine {
  product_id: number | string;
  name?: string;
  quantity: number;
  unit_rate: number;
  discount: number;
}
import { money } from '@/shared/utils/format';
import { useToast } from '@/shared/composables/useToast';

export function usePOS() {
  const { notify } = useToast();

  const history = ref<Row[]>([]);
  const customers = ref<Row[]>([]);
  const products = ref<Row[]>([]);
  const error = ref('');
  const saving = ref(false);
  const lastInvoice = ref('');

  const customerId = ref('');
  const invoiceNo = ref('');
  const paymentMode = ref('Cash');
  const notes = ref('');
  const lines = ref<CartLine[]>([]);

  const subtotal = computed(() => lines.value.reduce((sum, l) => sum + Number(l.quantity || 0) * Number(l.unit_rate || 0), 0));
  const discount = computed(() => lines.value.reduce((sum, l) => sum + Number(l.discount || 0), 0));
  const total = computed(() => Math.max(0, subtotal.value - discount.value));

  const lineTotal = (line: CartLine) => Math.max(0, Number(line.quantity || 0) * Number(line.unit_rate || 0) - Number(line.discount || 0));

  function addLine() {
    lines.value.push({ product_id: '', quantity: 1, unit_rate: 0, discount: 0 });
  }

  // Fill the editable rate from the product's default sale price.
  function setProduct(line: CartLine) {
    const product = products.value.find((x) => Number(x.id) === Number(line.product_id));
    if (product) line.unit_rate = Number(product.sale_price || 0);
  }

  function removeLine(index: number) {
    lines.value.splice(index, 1);
  }

  async function load() {
    error.value = '';
    try {
      history.value = await api.listRecords('sales');
      customers.value = await api.listRecords('customers');
      products.value = await api.listRecords('products');
      if (!invoiceNo.value) invoiceNo.value = 'POS-' + Date.now().toString().slice(-8);
    } catch (e) {
      error.value = String(e);
    }
  }

  async function postSale() {
    saving.value = true;
    error.value = '';
    try {
      if (!lines.value.length) throw new Error('Add at least one product');
      const result = await api.savePOSSale(
        {
          invoice_no: invoiceNo.value,
          customer_id: Number(customerId.value || 0),
          invoice_date: new Date().toISOString().slice(0, 10),
          payment_mode: paymentMode.value,
          notes: notes.value,
        },
        lines.value.map((l) => ({
          product_id: Number(l.product_id),
          quantity: Number(l.quantity),
          unit_rate: Number(l.unit_rate),
          discount: Number(l.discount || 0),
        })),
      );
      lastInvoice.value = result.invoice_no;
      notify(`Sale ${result.invoice_no} posted · ${money(result.total)}`);
      lines.value = [];
      paymentMode.value = 'Cash';
      notes.value = '';
      invoiceNo.value = '';
      await load();
    } catch (e) {
      error.value = String(e);
    } finally {
      saving.value = false;
    }
  }

  return {
    history, customers, products, error, saving, lastInvoice,
    customerId, invoiceNo, paymentMode, notes, lines,
    subtotal, discount, total, lineTotal,
    addLine, setProduct, removeLine, load, postSale,
  };
}

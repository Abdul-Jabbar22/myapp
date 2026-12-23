<script setup lang="ts">
import { onMounted } from 'vue';
import PageHeading from '@/shared/components/PageHeading.vue';
import { money } from '@/shared/utils/format';
import { useAuth } from '@/features/auth/useAuth';
import { useNav } from '@/app/useNav';
import { useLocalBackup } from '@/shared/composables/useLocalBackup';
import { useDashboard } from './useDashboard';

const { authUser } = useAuth();
const { go } = useNav();
const { backupDatabase } = useLocalBackup();
const { dashboard, dbPath, error, load, previewPdf } = useDashboard();

onMounted(load);
</script>

<template>
  <PageHeading eyebrow="OVERVIEW" title="" subtitle="Here’s what’s happening with your business today.">
    <template #title>Good morning, {{ authUser?.name }} <span>✦</span></template>
    <template #actions>
      <button class="btn btn-secondary" @click="previewPdf">▤ &nbsp; Preview PDF</button>
      <button class="btn btn-secondary" @click="backupDatabase">⇧ &nbsp; Backup data</button>
    </template>
  </PageHeading>

  <div class="metric-grid">
    <div class="metric-card"><div class="metric-top"><span>Total customers</span><span class="metric-icon blue">♙</span></div><strong>{{ dashboard.customers ?? '—' }}</strong><small>Registered accounts</small></div>
    <div class="metric-card"><div class="metric-top"><span>Total suppliers</span><span class="metric-icon purple">♧</span></div><strong>{{ dashboard.suppliers ?? '—' }}</strong><small>Active vendors</small></div>
    <div class="metric-card"><div class="metric-top"><span>Products</span><span class="metric-icon orange">▣</span></div><strong>{{ dashboard.products ?? '—' }}</strong><small>Items in catalogue</small></div>
    <div class="metric-card"><div class="metric-top"><span>Low stock alerts</span><span class="metric-icon red">⚑</span></div><strong>{{ dashboard.lowStock ?? '—' }}</strong><small>At or below reorder level</small></div>
  </div>

  <div class="finance-grid">
    <div class="finance-card">
      <div class="card-head"><div><h3>Sales this month</h3><p>Invoice value for the current month</p></div><span class="metric-icon green">↗</span></div>
      <strong>{{ money(dashboard.sales) }}</strong>
    </div>
    <div class="finance-card">
      <div class="card-head"><div><h3>Purchases this month</h3><p>Supplier bills for the current month</p></div><span class="metric-icon orange">↙</span></div>
      <strong>{{ money(dashboard.purchases) }}</strong>
    </div>
  </div>
  <div class="finance-grid">
    <div class="finance-card">
      <div class="card-head"><div><h3>Accounts receivable</h3><p>Outstanding customer balances</p></div><span class="metric-icon blue">←</span></div>
      <strong>{{ money(dashboard.receivables) }}</strong>
    </div>
    <div class="finance-card">
      <div class="card-head"><div><h3>Accounts payable</h3><p>Outstanding supplier balances</p></div><span class="metric-icon purple">→</span></div>
      <strong>{{ money(dashboard.payables) }}</strong>
    </div>
  </div>

  <div class="quick-card">
    <div class="card-head"><div><h3>Quick access</h3><p>Jump into your daily operations</p></div></div>
    <div class="quick-grid">
      <button @click="go('customers')"><span>♙</span><b>Customers</b><small>Manage accounts</small></button>
      <button @click="go('products')"><span>▣</span><b>Products</b><small>Manage catalogue</small></button>
      <button @click="go('sales')"><span>↗</span><b>Sales invoices</b><small>Record sales</small></button>
      <button @click="go('purchase_orders')"><span>▧</span><b>Purchase Orders</b><small>Order stock</small></button>
      <button @click="go('grn')"><span>⇩</span><b>GRN</b><small>Receive goods</small></button>
      <button @click="go('vouchers')"><span>⇄</span><b>Vouchers</b><small>Cash movement</small></button>
      <button @click="go('accounts')"><span>◎</span><b>Accounts</b><small>Chart of accounts</small></button>
    </div>
  </div>

  <div class="db-location"><span>Database file</span><code>{{ dbPath || 'Loading database path…' }}</code></div>
  <div v-if="error" class="error-banner">{{ error }}</div>
</template>

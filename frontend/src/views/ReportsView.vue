<script setup>
import { ref, computed, watch, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import api, { assetUrl } from '../lib/api'
import { downloadCsv } from '../lib/csv'

const route = useRoute()
const money = (n) => '৳' + Number(n || 0).toLocaleString('en-IN')

// Each report is its own route: /reports/:type
const REPORTS = {
  sales: { label: 'Sales Report', endpoint: '/reports/sales', ranged: true },
  purchases: { label: 'Purchase Report', endpoint: '/reports/purchases', ranged: true },
  'product-profit': { label: 'Product Profit Report', endpoint: '/reports/product-profit', ranged: true },
  tax: { label: 'VAT Summary', endpoint: '/reports/tax', ranged: true },
  'receivable-aging': { label: 'Receivables Aging', endpoint: '/reports/receivable-aging', ranged: false },
  'payable-aging': { label: 'Payables Aging', endpoint: '/reports/payable-aging', ranged: false },
  'customer-due': { label: 'Customer Due Report', endpoint: '/reports/customer-due', ranged: false },
  'supplier-due': { label: 'Supplier Due Report', endpoint: '/reports/supplier-due', ranged: false },
  stock: { label: 'Current Stock Report', endpoint: '/reports/stock', ranged: false },
  reorder: { label: 'Reorder Suggestions', endpoint: '/reports/reorder', ranged: false },
}
const type = computed(() => (REPORTS[route.params.type] ? route.params.type : 'sales'))
const active = computed(() => REPORTS[type.value])

// Receivables and payables aging share one layout; only the party and labels differ.
const isAging = computed(() => type.value === 'receivable-aging' || type.value === 'payable-aging')
const agingParty = computed(() => (type.value === 'payable-aging' ? 'Supplier' : 'Customer'))
const agingTotalLabel = computed(() => (type.value === 'payable-aging' ? 'Total payable' : 'Total due'))

const data = ref(null)
const loading = ref(false)

const today = new Date()
const pad = (n) => String(n).padStart(2, '0')
// Default both ends to today; the user widens the range as needed.
const iso = `${today.getFullYear()}-${pad(today.getMonth() + 1)}-${pad(today.getDate())}`
const from = ref(iso)
const to = ref(iso)

// Stock report: category filter.
const categories = ref([])
const categoryId = ref('')

async function load() {
  loading.value = true
  data.value = null
  try {
    const params = active.value.ranged ? { from: from.value, to: to.value } : {}
    if (type.value === 'stock' && categoryId.value) params.category_id = categoryId.value
    const res = await api.get(active.value.endpoint, { params })
    data.value = res.data.data
  } finally {
    loading.value = false
  }
}

watch(type, load)
watch(categoryId, () => {
  if (type.value === 'stock') load()
})

const fmtDate = (d) => new Date(d).toLocaleDateString()
const printPage = () => window.print()

// Build headers + raw-number rows per report type, then download as CSV.
function buildCsv() {
  const d = data.value
  if (!d) return null
  if (type.value === 'sales' || type.value === 'purchases') {
    const party = type.value === 'sales' ? 'Customer' : 'Supplier'
    const rows = d.items.map((r) => [
      r.invoice_no, (r.customer || r.supplier)?.name || '', fmtDate(r.created_at),
      r.total_amount, r.paid_amount, r.due,
    ])
    return { headers: ['Invoice', party, 'Date', 'Total', 'Paid', 'Due'], rows }
  }
  if (type.value === 'product-profit') {
    return {
      headers: ['Product', 'Units Sold', 'Revenue', 'COGS', 'Profit', 'Margin %'],
      rows: d.items.map((r) => [r.name, r.quantity_sold, r.revenue, r.cogs, r.profit, r.margin.toFixed(1)]),
    }
  }
  if (type.value === 'reorder') {
    return {
      headers: ['Product', 'SKU', 'Supplier', 'In stock', 'Reorder level', 'Suggested qty', 'Est. cost'],
      rows: d.items.map((r) => [r.name, r.sku, r.supplier || '', r.quantity, r.reorder_level, r.suggested_qty, r.estimated_cost]),
    }
  }
  if (type.value === 'tax') {
    return {
      headers: ['Metric', 'Amount'],
      rows: [
        ['Net sales', d.net_sales],
        ['Output tax (VAT collected)', d.output_tax],
        ['Net purchases', d.net_purchases],
        ['Input tax (VAT paid)', d.input_tax],
        ['VAT payable', d.vat_payable],
      ],
    }
  }
  if (isAging.value) {
    return {
      headers: [agingParty.value, 'Current', '31-60 days', '61-90 days', '90+ days', 'Total'],
      rows: d.rows.map((r) => [r.customer || '—', r.current, r.days_30, r.days_60, r.days_90, r.total]),
    }
  }
  if (type.value === 'customer-due' || type.value === 'supplier-due') {
    const list = d.customers || d.suppliers || []
    return { headers: ['Name', 'Phone', 'Due'], rows: list.map((r) => [r.name, r.phone || '', r.due]) }
  }
  if (type.value === 'stock') {
    return {
      headers: ['Product', 'SKU', 'Category', 'Qty', 'Cost', 'Value'],
      rows: d.items.map((p) => [p.name, p.sku, p.category?.name || '', p.quantity, p.cost_price, p.quantity * p.cost_price]),
    }
  }
  return null
}

const canExport = computed(() => {
  const c = buildCsv()
  return !!c && c.rows.length > 0
})

function exportCsv() {
  const c = buildCsv()
  if (!c || !c.rows.length) return
  downloadCsv(`${type.value}-report-${new Date().toISOString().slice(0, 10)}.csv`, c.headers, c.rows)
}

onMounted(async () => {
  try {
    const res = await api.get('/categories', { params: { per_page: 100 } })
    categories.value = res.data.data
  } catch (e) {
    /* categories are only needed for the stock filter */
  }
  load()
})
</script>

<template>
  <div>
    <div class="mb-6 flex flex-wrap items-center justify-between gap-3">
      <h1 class="text-2xl font-bold">{{ active.label }}</h1>
      <div class="flex gap-2 print:hidden">
        <button class="btn-ghost" :disabled="!canExport" @click="exportCsv">⬇️ Export CSV</button>
        <button class="btn-ghost" @click="printPage">🖨️ Print</button>
      </div>
    </div>

    <!-- Date range (sales/purchase only) -->
    <div v-if="active.ranged" class="card mb-4 flex flex-wrap items-end gap-3 p-4 print:hidden">
      <div>
        <label class="label">From</label>
        <input v-model="from" type="date" class="input" />
      </div>
      <div>
        <label class="label">To</label>
        <input v-model="to" type="date" class="input" />
      </div>
      <button class="btn-primary" @click="load">Apply</button>
    </div>

    <!-- Category filter (stock report only) -->
    <div v-if="type === 'stock'" class="card mb-4 flex flex-wrap items-center gap-3 p-4 print:hidden">
      <span class="text-sm font-medium text-slate-600 dark:text-slate-300">Filter by Category</span>
      <select v-model="categoryId" class="input max-w-xs">
        <option value="">All Categories</option>
        <option v-for="c in categories" :key="c.id" :value="c.id">{{ c.name }}</option>
      </select>
      <span v-if="data" class="ml-auto rounded-full bg-brand-50 px-3 py-1 text-xs font-medium text-brand-700 dark:bg-brand-600/20 dark:text-brand-200">
        {{ data.items.length }} product(s)
      </span>
    </div>

    <div v-if="loading" class="py-16 text-center text-slate-400">Loading…</div>

    <div v-else-if="data" class="space-y-4">
      <!-- Summary for sales / purchase reports -->
      <div v-if="active.ranged && type !== 'product-profit' && type !== 'tax'" class="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <div class="card p-4"><div class="text-sm text-slate-500">Invoices</div><div class="text-xl font-bold">{{ data.summary.count }}</div></div>
        <div class="card p-4"><div class="text-sm text-slate-500">Total</div><div class="text-xl font-bold">{{ money(data.summary.total) }}</div></div>
        <div class="card p-4"><div class="text-sm text-slate-500">Paid</div><div class="text-xl font-bold text-emerald-600">{{ money(data.summary.paid) }}</div></div>
        <div class="card p-4"><div class="text-sm text-slate-500">Due</div><div class="text-xl font-bold text-amber-600">{{ money(data.summary.due) }}</div></div>
      </div>

      <!-- Summary for the product profit report -->
      <div v-if="type === 'product-profit'" class="grid grid-cols-3 gap-4">
        <div class="card p-4"><div class="text-sm text-slate-500">Revenue</div><div class="text-xl font-bold">{{ money(data.summary.revenue) }}</div></div>
        <div class="card p-4"><div class="text-sm text-slate-500">Cost of goods</div><div class="text-xl font-bold text-slate-600 dark:text-slate-300">{{ money(data.summary.cogs) }}</div></div>
        <div class="card p-4"><div class="text-sm text-slate-500">Gross profit</div><div class="text-xl font-bold" :class="data.summary.profit < 0 ? 'text-red-600' : 'text-emerald-600'">{{ money(data.summary.profit) }}</div></div>
      </div>

      <!-- Aging (receivables / payables): bucket totals -->
      <div v-if="isAging" class="grid grid-cols-2 gap-4 lg:grid-cols-5">
        <div class="card p-4"><div class="text-sm text-slate-500">Current</div><div class="text-xl font-bold text-emerald-600">{{ money(data.totals.current) }}</div></div>
        <div class="card p-4"><div class="text-sm text-slate-500">31–60 days</div><div class="text-xl font-bold text-amber-600">{{ money(data.totals.days_30) }}</div></div>
        <div class="card p-4"><div class="text-sm text-slate-500">61–90 days</div><div class="text-xl font-bold text-orange-600">{{ money(data.totals.days_60) }}</div></div>
        <div class="card p-4"><div class="text-sm text-slate-500">90+ days</div><div class="text-xl font-bold text-red-600">{{ money(data.totals.days_90) }}</div></div>
        <div class="card p-4"><div class="text-sm text-slate-500">{{ agingTotalLabel }}</div><div class="text-xl font-bold">{{ money(data.totals.total) }}</div></div>
      </div>

      <!-- VAT summary -->
      <template v-if="type === 'tax'">
        <div class="grid grid-cols-2 gap-4 lg:grid-cols-3">
          <div class="card p-4"><div class="text-sm text-slate-500">Output tax (sales VAT)</div><div class="text-xl font-bold text-emerald-600">{{ money(data.output_tax) }}</div></div>
          <div class="card p-4"><div class="text-sm text-slate-500">Input tax (purchase VAT)</div><div class="text-xl font-bold text-blue-600">{{ money(data.input_tax) }}</div></div>
          <div class="card p-4" :class="data.vat_payable >= 0 ? '' : 'bg-emerald-50 dark:bg-emerald-500/10'">
            <div class="text-sm text-slate-500">{{ data.vat_payable >= 0 ? 'VAT payable' : 'VAT refundable' }}</div>
            <div class="text-xl font-bold" :class="data.vat_payable >= 0 ? 'text-slate-800 dark:text-slate-100' : 'text-emerald-600'">{{ money(Math.abs(data.vat_payable)) }}</div>
          </div>
        </div>
        <div class="card overflow-hidden">
          <table class="w-full text-left text-sm">
            <tbody class="divide-y divide-slate-100 dark:divide-slate-700">
              <tr><td class="px-4 py-3 text-slate-500">Net sales (excl. VAT)</td><td class="px-4 py-3 text-right font-medium">{{ money(data.net_sales) }}</td></tr>
              <tr><td class="px-4 py-3 text-slate-500">Output tax collected on sales</td><td class="px-4 py-3 text-right font-medium text-emerald-600">{{ money(data.output_tax) }}</td></tr>
              <tr><td class="px-4 py-3 text-slate-500">Net purchases (excl. VAT)</td><td class="px-4 py-3 text-right font-medium">{{ money(data.net_purchases) }}</td></tr>
              <tr><td class="px-4 py-3 text-slate-500">Input tax paid on purchases</td><td class="px-4 py-3 text-right font-medium text-blue-600">{{ money(data.input_tax) }}</td></tr>
              <tr class="border-t-2 border-slate-300 bg-slate-50 font-bold dark:border-slate-600 dark:bg-slate-700/40">
                <td class="px-4 py-3">{{ data.vat_payable >= 0 ? 'VAT payable to tax office' : 'VAT refund due' }}</td>
                <td class="px-4 py-3 text-right">{{ money(Math.abs(data.vat_payable)) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>

      <!-- Reorder suggestions: budget total -->
      <div v-if="type === 'reorder'" class="card flex flex-wrap items-center justify-between gap-2 p-4">
        <span class="text-sm text-slate-500">{{ data.items.length }} product(s) need reordering</span>
        <span><span class="text-sm text-slate-500">Estimated purchase cost: </span><span class="text-xl font-bold text-brand-600">{{ money(data.total_estimated_cost) }}</span></span>
      </div>

      <!-- Due / stock totals -->
      <div v-if="type === 'customer-due' || type === 'supplier-due'" class="card p-4">
        <span class="text-sm text-slate-500">Total Outstanding: </span>
        <span class="text-xl font-bold text-amber-600">{{ money(data.total_due) }}</span>
      </div>
      <div v-if="type === 'stock'" class="card p-4">
        <span class="text-sm text-slate-500">Total Stock Value: </span>
        <span class="text-xl font-bold text-brand-600">{{ money(data.total_value) }}</span>
      </div>

      <!-- Tables -->
      <div class="card overflow-hidden">
        <div class="overflow-x-auto">
          <!-- Sales -->
          <table v-if="type === 'sales'" class="w-full text-left text-sm">
            <thead class="bg-slate-50 text-xs uppercase text-slate-500 dark:bg-slate-700/40">
              <tr><th class="px-4 py-3">Invoice</th><th class="px-4 py-3">Customer</th><th class="px-4 py-3">Date</th><th class="px-4 py-3">Total</th><th class="px-4 py-3">Paid</th><th class="px-4 py-3">Due</th></tr>
            </thead>
            <tbody class="divide-y divide-slate-100 dark:divide-slate-700">
              <tr v-if="!data.items.length"><td colspan="6" class="px-4 py-8 text-center text-slate-400">No records</td></tr>
              <tr v-for="s in data.items" :key="s.id">
                <td class="px-4 py-3 font-medium">{{ s.invoice_no }}</td><td class="px-4 py-3">{{ s.customer?.name }}</td>
                <td class="px-4 py-3 text-slate-400">{{ fmtDate(s.created_at) }}</td><td class="px-4 py-3">{{ money(s.total_amount) }}</td>
                <td class="px-4 py-3 text-emerald-600">{{ money(s.paid_amount) }}</td><td class="px-4 py-3 text-amber-600">{{ money(s.due) }}</td>
              </tr>
            </tbody>
          </table>

          <!-- Purchases -->
          <table v-else-if="type === 'purchases'" class="w-full text-left text-sm">
            <thead class="bg-slate-50 text-xs uppercase text-slate-500 dark:bg-slate-700/40">
              <tr><th class="px-4 py-3">Invoice</th><th class="px-4 py-3">Supplier</th><th class="px-4 py-3">Date</th><th class="px-4 py-3">Total</th><th class="px-4 py-3">Paid</th><th class="px-4 py-3">Due</th></tr>
            </thead>
            <tbody class="divide-y divide-slate-100 dark:divide-slate-700">
              <tr v-if="!data.items.length"><td colspan="6" class="px-4 py-8 text-center text-slate-400">No records</td></tr>
              <tr v-for="p in data.items" :key="p.id">
                <td class="px-4 py-3 font-medium">{{ p.invoice_no }}</td><td class="px-4 py-3">{{ p.supplier?.name }}</td>
                <td class="px-4 py-3 text-slate-400">{{ fmtDate(p.created_at) }}</td><td class="px-4 py-3">{{ money(p.total_amount) }}</td>
                <td class="px-4 py-3 text-emerald-600">{{ money(p.paid_amount) }}</td><td class="px-4 py-3 text-amber-600">{{ money(p.due) }}</td>
              </tr>
            </tbody>
          </table>

          <!-- Product profit -->
          <table v-else-if="type === 'product-profit'" class="w-full text-left text-sm">
            <thead class="bg-slate-50 text-xs uppercase text-slate-500 dark:bg-slate-700/40">
              <tr><th class="px-4 py-3">Product</th><th class="px-4 py-3 text-right">Units Sold</th><th class="px-4 py-3 text-right">Revenue</th><th class="px-4 py-3 text-right">COGS</th><th class="px-4 py-3 text-right">Profit</th><th class="px-4 py-3 text-right">Margin</th></tr>
            </thead>
            <tbody class="divide-y divide-slate-100 dark:divide-slate-700">
              <tr v-if="!data.items.length"><td colspan="6" class="px-4 py-8 text-center text-slate-400">No sales in this range</td></tr>
              <tr v-for="r in data.items" :key="r.product_id">
                <td class="px-4 py-3 font-medium">{{ r.name }}</td>
                <td class="px-4 py-3 text-right text-slate-500">{{ r.quantity_sold }}</td>
                <td class="px-4 py-3 text-right">{{ money(r.revenue) }}</td>
                <td class="px-4 py-3 text-right text-slate-500">{{ money(r.cogs) }}</td>
                <td class="px-4 py-3 text-right font-semibold" :class="r.profit < 0 ? 'text-red-600' : 'text-emerald-600'">{{ money(r.profit) }}</td>
                <td class="px-4 py-3 text-right">{{ r.margin.toFixed(1) }}%</td>
              </tr>
            </tbody>
          </table>

          <!-- Reorder suggestions -->
          <table v-else-if="type === 'reorder'" class="w-full text-left text-sm">
            <thead class="bg-slate-50 text-xs uppercase text-slate-500 dark:bg-slate-700/40">
              <tr><th class="px-4 py-3">Product</th><th class="px-4 py-3">Supplier</th><th class="px-4 py-3 text-right">In stock</th><th class="px-4 py-3 text-right">Reorder level</th><th class="px-4 py-3 text-right">Suggested qty</th><th class="px-4 py-3 text-right">Est. cost</th></tr>
            </thead>
            <tbody class="divide-y divide-slate-100 dark:divide-slate-700">
              <tr v-if="!data.items.length"><td colspan="6" class="px-4 py-8 text-center text-slate-400">Everything is sufficiently stocked 🎉</td></tr>
              <tr v-for="r in data.items" :key="r.product_id">
                <td class="px-4 py-3">
                  <div class="font-medium">{{ r.name }}</div>
                  <div class="text-xs text-slate-400">{{ r.sku }}</div>
                </td>
                <td class="px-4 py-3">{{ r.supplier || '—' }}</td>
                <td class="px-4 py-3 text-right font-semibold text-red-600">{{ r.quantity }}</td>
                <td class="px-4 py-3 text-right text-slate-400">{{ r.reorder_level }}</td>
                <td class="px-4 py-3 text-right font-semibold text-brand-600">{{ r.suggested_qty }}</td>
                <td class="px-4 py-3 text-right">{{ money(r.estimated_cost) }}</td>
              </tr>
            </tbody>
          </table>

          <!-- Aging: receivables / payables -->
          <table v-else-if="isAging" class="w-full text-left text-sm">
            <thead class="bg-slate-50 text-xs uppercase text-slate-500 dark:bg-slate-700/40">
              <tr><th class="px-4 py-3">{{ agingParty }}</th><th class="px-4 py-3 text-right">Current</th><th class="px-4 py-3 text-right">31–60</th><th class="px-4 py-3 text-right">61–90</th><th class="px-4 py-3 text-right">90+</th><th class="px-4 py-3 text-right">Total</th></tr>
            </thead>
            <tbody class="divide-y divide-slate-100 dark:divide-slate-700">
              <tr v-if="!data.rows.length"><td colspan="6" class="px-4 py-8 text-center text-slate-400">Nothing outstanding 🎉</td></tr>
              <tr v-for="r in data.rows" :key="r.customer_id">
                <td class="px-4 py-3 font-medium">{{ r.customer || '—' }}</td>
                <td class="px-4 py-3 text-right">{{ r.current ? money(r.current) : '' }}</td>
                <td class="px-4 py-3 text-right text-amber-600">{{ r.days_30 ? money(r.days_30) : '' }}</td>
                <td class="px-4 py-3 text-right text-orange-600">{{ r.days_60 ? money(r.days_60) : '' }}</td>
                <td class="px-4 py-3 text-right text-red-600">{{ r.days_90 ? money(r.days_90) : '' }}</td>
                <td class="px-4 py-3 text-right font-semibold">{{ money(r.total) }}</td>
              </tr>
            </tbody>
          </table>

          <!-- Customer / Supplier due -->
          <table v-else-if="type === 'customer-due' || type === 'supplier-due'" class="w-full text-left text-sm">
            <thead class="bg-slate-50 text-xs uppercase text-slate-500 dark:bg-slate-700/40">
              <tr><th class="px-4 py-3">Name</th><th class="px-4 py-3">Phone</th><th class="px-4 py-3">Due</th></tr>
            </thead>
            <tbody class="divide-y divide-slate-100 dark:divide-slate-700">
              <tr v-for="row in (data.customers || data.suppliers)" :key="row.id">
                <td class="px-4 py-3 font-medium">{{ row.name }}</td><td class="px-4 py-3 text-slate-400">{{ row.phone }}</td>
                <td class="px-4 py-3 font-semibold text-amber-600">{{ money(row.due) }}</td>
              </tr>
              <tr v-if="!(data.customers || data.suppliers || []).length"><td colspan="3" class="px-4 py-8 text-center text-slate-400">No outstanding dues 🎉</td></tr>
            </tbody>
          </table>

          <!-- Stock -->
          <table v-else-if="type === 'stock'" class="w-full text-left text-sm">
            <thead class="bg-slate-50 text-xs uppercase text-slate-500 dark:bg-slate-700/40">
              <tr><th class="px-4 py-3">Product</th><th class="px-4 py-3">SKU</th><th class="px-4 py-3">Category</th><th class="px-4 py-3">Qty</th><th class="px-4 py-3">Cost</th><th class="px-4 py-3">Value</th></tr>
            </thead>
            <tbody class="divide-y divide-slate-100 dark:divide-slate-700">
              <tr v-for="p in data.items" :key="p.id">
                <td class="px-4 py-3">
                  <div class="flex items-center gap-2">
                    <img v-if="p.image" :src="assetUrl(p.image)" class="h-8 w-8 rounded border border-slate-200 object-cover" />
                    <span v-else class="grid h-8 w-8 place-items-center rounded bg-slate-100 text-[9px] text-slate-400 dark:bg-slate-700">IMG</span>
                    <span class="font-medium">{{ p.name }}</span>
                  </div>
                </td>
                <td class="px-4 py-3 text-slate-400">{{ p.sku }}</td>
                <td class="px-4 py-3">{{ p.category?.name }}</td>
                <td class="px-4 py-3"><span :class="p.quantity <= 10 ? 'font-semibold text-red-600' : ''">{{ p.quantity }}</span></td>
                <td class="px-4 py-3">{{ money(p.cost_price) }}</td><td class="px-4 py-3 font-medium">{{ money(p.quantity * p.cost_price) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </div>
</template>

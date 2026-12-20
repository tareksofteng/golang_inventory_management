<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import api, { assetUrl } from '../lib/api'
import Modal from '../components/Modal.vue'
import ProductPicker from '../components/ProductPicker.vue'
import InvoiceModal from '../components/InvoiceModal.vue'

const money = (n) => '৳' + Number(n || 0).toLocaleString('en-IN')

const purchases = ref([])
const meta = ref({ page: 1, total: 0, total_pages: 1 })
const page = ref(1)
const loading = ref(false)
const from = ref('')
const to = ref('')

const suppliers = ref([])
const products = ref([])

const invoiceId = ref(null) // open the invoice modal for this purchase
const selectedSupplier = computed(() => suppliers.value.find((s) => s.id === Number(form.supplier_id)))

const showModal = ref(false)
const saving = ref(false)
const formError = ref('')
const form = reactive({ supplier_id: '', discount: 0, tax_percent: 0, paid_amount: 0, note: '', items: [] })

// ---- Accounting calculations ----
const subtotal = computed(() => form.items.reduce((s, it) => s + Number(it.quantity || 0) * Number(it.unit_cost || 0), 0))
const discount = computed(() => Math.min(Math.max(Number(form.discount) || 0, 0), subtotal.value))
const taxable = computed(() => subtotal.value - discount.value)
const taxAmount = computed(() => (taxable.value * (Number(form.tax_percent) || 0)) / 100)
const grandTotal = computed(() => taxable.value + taxAmount.value)
const due = computed(() => grandTotal.value - (Number(form.paid_amount) || 0))

// Total units across all lines — shown in the sticky footer.
const totalUnits = computed(() => form.items.reduce((s, it) => s + (Number(it.quantity) || 0), 0))
const canSave = computed(() => form.items.length > 0 && !saving.value)

// Purchases have no stock ceiling — you can buy any quantity.
function stepQty(it, delta) {
  it.quantity = Math.max(1, (Number(it.quantity) || 0) + delta)
}
function payFull() {
  form.paid_amount = Number(grandTotal.value.toFixed(2))
}

async function load() {
  loading.value = true
  try {
    const params = { page: page.value, per_page: 10 }
    if (from.value) params.from = from.value
    if (to.value) params.to = to.value
    const { data } = await api.get('/purchases', { params })
    purchases.value = data.data
    meta.value = data.meta
  } finally {
    loading.value = false
  }
}

// A date-filter change resets to the first page before reloading.
function applyFilters() {
  page.value = 1
  load()
}

function openCreate() {
  form.supplier_id = suppliers.value[0]?.id || ''
  form.discount = 0
  form.tax_percent = 0
  form.paid_amount = 0
  form.note = ''
  form.items = []
  formError.value = ''
  showModal.value = true
}

function addProduct(p) {
  const existing = form.items.find((it) => it.product_id === p.id)
  if (existing) {
    existing.quantity++
    return
  }
  form.items.push({ product_id: p.id, name: p.name, sku: p.sku, image: p.image, quantity: 1, unit_cost: p.cost_price || 0 })
}
const removeRow = (i) => form.items.splice(i, 1)

async function voidPurchase(p) {
  if (!confirm(`Void purchase ${p.invoice_no}? This reverses its stock and supplier due.`)) return
  await api.delete(`/purchases/${p.id}`)
  if (purchases.value.length === 1 && page.value > 1) page.value--
  load()
}

async function save() {
  if (!form.items.length) {
    formError.value = 'Add at least one product'
    return
  }
  saving.value = true
  formError.value = ''
  try {
    await api.post('/purchases', {
      supplier_id: Number(form.supplier_id),
      discount: discount.value,
      tax_percent: Number(form.tax_percent) || 0,
      paid_amount: Number(form.paid_amount) || 0,
      note: form.note,
      items: form.items.map((it) => ({
        product_id: Number(it.product_id),
        quantity: Number(it.quantity),
        unit_cost: Number(it.unit_cost),
      })),
    })
    showModal.value = false
    page.value = 1
    load()
  } catch (e) {
    formError.value = e.response?.data?.message || 'Failed to save purchase'
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  const [sup, prod] = await Promise.all([
    api.get('/suppliers', { params: { per_page: 100 } }),
    api.get('/products', { params: { per_page: 100 } }),
  ])
  suppliers.value = sup.data.data
  products.value = prod.data.data
  load()
})
</script>

<template>
  <div>
    <div class="mb-6 flex flex-wrap items-center justify-between gap-3">
      <h1 class="text-2xl font-bold">Purchases</h1>
      <div class="flex flex-wrap items-center gap-2">
        <div class="flex items-center gap-1 text-sm text-slate-400">
          <input v-model="from" type="date" class="input" title="From date" @change="applyFilters" />
          <span>–</span>
          <input v-model="to" type="date" class="input" title="To date" @change="applyFilters" />
        </div>
        <button v-if="from || to" class="btn-ghost whitespace-nowrap" @click="from = ''; to = ''; applyFilters()">Clear</button>
        <button class="btn-primary whitespace-nowrap" @click="openCreate">+ New Purchase</button>
      </div>
    </div>

    <div class="card overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full text-left text-sm">
          <thead class="border-b border-slate-200 bg-slate-50 text-xs uppercase text-slate-500 dark:border-slate-700 dark:bg-slate-700/40">
            <tr>
              <th class="px-4 py-3">Invoice</th><th class="px-4 py-3">Supplier</th>
              <th class="px-4 py-3">Total</th><th class="px-4 py-3">Paid</th>
              <th class="px-4 py-3">Due</th><th class="px-4 py-3">Date</th>
              <th class="px-4 py-3 text-right">Actions</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100 dark:divide-slate-700">
            <tr v-if="loading"><td colspan="7" class="px-4 py-10 text-center text-slate-400">Loading…</td></tr>
            <tr v-else-if="!purchases.length"><td colspan="7" class="px-4 py-10 text-center text-slate-400">{{ (from || to) ? 'No purchases in this date range' : 'No purchases yet' }}</td></tr>
            <tr v-for="p in purchases" :key="p.id" class="hover:bg-slate-50 dark:hover:bg-slate-700/30">
              <td class="px-4 py-3 font-medium">{{ p.invoice_no }}</td>
              <td class="px-4 py-3">{{ p.supplier?.name }}</td>
              <td class="px-4 py-3">{{ money(p.total_amount) }}</td>
              <td class="px-4 py-3 text-emerald-600">{{ money(p.paid_amount) }}</td>
              <td class="px-4 py-3">
                <span v-if="p.due > 0" class="badge bg-amber-100 text-amber-700 dark:bg-amber-500/20 dark:text-amber-300">{{ money(p.due) }}</span>
                <span v-else class="badge bg-emerald-100 text-emerald-700 dark:bg-emerald-500/20 dark:text-emerald-300">Paid</span>
              </td>
              <td class="px-4 py-3 text-slate-400">{{ new Date(p.created_at).toLocaleDateString() }}</td>
              <td class="px-4 py-3 text-right">
                <button class="btn-ghost !px-2 !py-1 text-xs" @click="invoiceId = p.id">Invoice</button>
                <button class="btn-danger !px-2 !py-1 text-xs" @click="voidPurchase(p)">Void</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div class="flex items-center justify-between border-t border-slate-200 px-4 py-3 text-sm dark:border-slate-700">
        <span class="text-slate-500">Page {{ meta.page }} of {{ meta.total_pages || 1 }} · {{ meta.total }} total</span>
        <div class="flex gap-2">
          <button class="btn-ghost !py-1" :disabled="page <= 1" @click="page--; load()">Prev</button>
          <button class="btn-ghost !py-1" :disabled="page >= meta.total_pages" @click="page++; load()">Next</button>
        </div>
      </div>
    </div>

    <!-- New purchase modal (enterprise layout) -->
    <Modal v-if="showModal" title="New Purchase" size="max-w-5xl" @close="showModal = false">
      <form class="space-y-5" @submit.prevent="save">
        <div v-if="formError" class="flex items-center gap-2 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-600 dark:bg-red-500/10">
          <svg class="h-4 w-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M12 9v3.75m-9.303 3.376c-.866 1.5.217 3.374 1.948 3.374h14.71c1.73 0 2.813-1.874 1.948-3.374L13.949 3.378c-.866-1.5-3.032-1.5-3.898 0L2.697 16.126ZM12 15.75h.007v.008H12v-.008Z" /></svg>
          {{ formError }}
        </div>

        <!-- Step 1: supplier + product search -->
        <div class="grid gap-4 sm:grid-cols-2">
          <div>
            <label class="label flex items-center gap-1.5">
              <span class="grid h-5 w-5 place-items-center rounded-full bg-brand-100 text-[10px] font-bold text-brand-700 dark:bg-brand-500/20 dark:text-brand-300">1</span>
              Supplier
            </label>
            <select v-model="form.supplier_id" class="input">
              <option v-for="s in suppliers" :key="s.id" :value="s.id">{{ s.name }}</option>
            </select>
            <div v-if="selectedSupplier" class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 rounded-lg border border-slate-200 bg-slate-50 px-3 py-2 text-xs text-slate-500 dark:border-slate-700 dark:bg-slate-700/40">
              <span v-if="selectedSupplier.phone" class="inline-flex items-center gap-1"><svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6"><path stroke-linecap="round" stroke-linejoin="round" d="M2.25 6.75c0 8.284 6.716 15 15 15h2.25a2.25 2.25 0 0 0 2.25-2.25v-1.372c0-.516-.351-.966-.852-1.091l-4.423-1.106c-.44-.11-.902.055-1.173.417l-.97 1.293c-.282.376-.769.542-1.21.38a12.035 12.035 0 0 1-7.143-7.143c-.162-.441.004-.928.38-1.21l1.293-.97c.363-.271.527-.734.417-1.173L6.963 3.102a1.125 1.125 0 0 0-1.091-.852H4.5A2.25 2.25 0 0 0 2.25 4.5v2.25Z" /></svg>{{ selectedSupplier.phone }}</span>
              <span v-if="selectedSupplier.address" class="inline-flex items-center gap-1"><svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6"><path stroke-linecap="round" stroke-linejoin="round" d="M15 10.5a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z" /><path stroke-linecap="round" stroke-linejoin="round" d="M19.5 10.5c0 7.142-7.5 11.25-7.5 11.25S4.5 17.642 4.5 10.5a7.5 7.5 0 1 1 15 0Z" /></svg>{{ selectedSupplier.address }}</span>
              <span v-if="selectedSupplier.due > 0" class="inline-flex items-center gap-1 font-medium text-amber-600 dark:text-amber-400">Existing due: {{ money(selectedSupplier.due) }}</span>
            </div>
          </div>
          <div>
            <label class="label flex items-center gap-1.5">
              <span class="grid h-5 w-5 place-items-center rounded-full bg-brand-100 text-[10px] font-bold text-brand-700 dark:bg-brand-500/20 dark:text-brand-300">2</span>
              Add product
            </label>
            <ProductPicker :products="products" @select="addProduct" />
            <p class="mt-1.5 text-xs text-slate-400">Search by name or SKU, then set quantity and unit cost below.</p>
          </div>
        </div>

        <!-- Step 2: line items -->
        <div class="overflow-hidden rounded-xl border border-slate-200 dark:border-slate-700">
          <div class="flex items-center justify-between border-b border-slate-200 bg-slate-50 px-4 py-2.5 dark:border-slate-700 dark:bg-slate-700/40">
            <span class="text-sm font-semibold">Items</span>
            <span class="badge bg-brand-100 text-brand-700 dark:bg-brand-500/20 dark:text-brand-300">{{ form.items.length }} line{{ form.items.length === 1 ? '' : 's' }}</span>
          </div>
          <table class="w-full text-left text-sm">
            <thead class="text-xs uppercase text-slate-400">
              <tr>
                <th class="px-4 py-2 font-medium">Product</th>
                <th class="w-36 px-3 py-2 text-center font-medium">Qty</th>
                <th class="w-36 px-3 py-2 font-medium">Unit cost</th>
                <th class="w-32 px-4 py-2 text-right font-medium">Subtotal</th>
                <th class="w-10 px-2 py-2"></th>
              </tr>
            </thead>
            <tbody class="divide-y divide-slate-100 dark:divide-slate-700">
              <tr v-if="!form.items.length">
                <td colspan="5" class="px-4 py-10 text-center">
                  <svg class="mx-auto mb-2 h-8 w-8 text-slate-300 dark:text-slate-600" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.5"><path stroke-linecap="round" stroke-linejoin="round" d="M15.75 10.5V6a3.75 3.75 0 1 0-7.5 0v4.5m11.356-1.993 1.263 12c.07.665-.45 1.243-1.119 1.243H4.25a1.125 1.125 0 0 1-1.12-1.243l1.264-12A1.125 1.125 0 0 1 5.513 7.5h12.974c.576 0 1.059.435 1.119 1.007Z" /></svg>
                  <p class="text-sm text-slate-400">No items yet — search a product above to start the purchase.</p>
                </td>
              </tr>
              <tr v-for="(it, i) in form.items" :key="it.product_id" class="align-middle">
                <td class="px-4 py-2.5">
                  <div class="flex items-center gap-2.5">
                    <img v-if="it.image" :src="assetUrl(it.image)" class="h-9 w-9 rounded-lg border border-slate-200 object-cover dark:border-slate-600" />
                    <span v-else class="grid h-9 w-9 place-items-center rounded-lg bg-slate-100 text-[9px] text-slate-400 dark:bg-slate-600">IMG</span>
                    <div class="min-w-0">
                      <div class="truncate font-medium">{{ it.name }}</div>
                      <div class="text-xs text-slate-400">{{ it.sku }}</div>
                    </div>
                  </div>
                </td>
                <td class="px-3 py-2.5">
                  <div class="mx-auto flex w-fit items-center rounded-lg border border-slate-200 dark:border-slate-600">
                    <button type="button" class="grid h-8 w-8 place-items-center text-slate-500 hover:bg-slate-100 disabled:opacity-40 dark:hover:bg-slate-700" :disabled="it.quantity <= 1" @click="stepQty(it, -1)">−</button>
                    <input v-model.number="it.quantity" type="number" min="1" class="w-12 border-x border-slate-200 bg-transparent py-1.5 text-center text-sm focus:outline-none dark:border-slate-600" />
                    <button type="button" class="grid h-8 w-8 place-items-center text-slate-500 hover:bg-slate-100 dark:hover:bg-slate-700" @click="stepQty(it, 1)">+</button>
                  </div>
                </td>
                <td class="px-3 py-2.5">
                  <div class="flex items-center rounded-lg border border-slate-200 focus-within:border-brand-400 focus-within:ring-2 focus-within:ring-brand-100 dark:border-slate-600 dark:focus-within:ring-brand-500/20">
                    <span class="pl-2 text-xs text-slate-400">৳</span>
                    <input v-model.number="it.unit_cost" type="number" step="any" min="0" class="w-full bg-transparent px-1.5 py-1.5 text-sm focus:outline-none" />
                  </div>
                </td>
                <td class="px-4 py-2.5 text-right font-semibold tabular-nums">{{ money(it.quantity * it.unit_cost) }}</td>
                <td class="px-2 py-2.5">
                  <button type="button" class="grid h-7 w-7 place-items-center rounded-lg text-slate-400 transition hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-500/10" title="Remove" @click="removeRow(i)">
                    <svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.8"><path stroke-linecap="round" stroke-linejoin="round" d="M6 18 18 6M6 6l12 12" /></svg>
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- Step 3: note + summary -->
        <div class="grid gap-5 lg:grid-cols-5">
          <div class="lg:col-span-2">
            <label class="label">Note</label>
            <textarea v-model="form.note" rows="5" class="input" placeholder="Optional remark / reference"></textarea>
          </div>

          <div class="space-y-2.5 rounded-xl border border-slate-200 bg-slate-50 p-4 text-sm dark:border-slate-700 dark:bg-slate-700/40 lg:col-span-3">
            <div class="flex items-center justify-between">
              <span class="text-slate-500">Subtotal</span><span class="font-medium tabular-nums">{{ money(subtotal) }}</span>
            </div>
            <div class="flex items-center justify-between">
              <span class="text-slate-500">Discount (৳)</span>
              <input v-model.number="form.discount" type="number" step="any" min="0" class="input !w-32 !py-1 text-right" />
            </div>
            <div class="flex items-center justify-between">
              <span class="text-slate-500">VAT / Tax (%)</span>
              <input v-model.number="form.tax_percent" type="number" step="any" min="0" class="input !w-32 !py-1 text-right" />
            </div>
            <div class="flex items-center justify-between text-slate-500">
              <span>Tax amount</span><span class="tabular-nums">{{ money(taxAmount) }}</span>
            </div>
            <div class="flex items-center justify-between rounded-lg bg-brand-50 px-3 py-2 text-base font-bold dark:bg-brand-500/10">
              <span>Grand total</span><span class="text-brand-600 tabular-nums dark:text-brand-300">{{ money(grandTotal) }}</span>
            </div>
            <div class="flex items-center justify-between">
              <span class="flex items-center gap-2 text-slate-500">Paid
                <button type="button" class="rounded-md bg-brand-100 px-2 py-0.5 text-xs font-medium text-brand-700 hover:bg-brand-200 dark:bg-brand-500/20 dark:text-brand-300" @click="payFull">Full</button>
              </span>
              <input v-model.number="form.paid_amount" type="number" step="any" min="0" class="input !w-32 !py-1 text-right" />
            </div>
            <div class="flex items-center justify-between border-t border-slate-200 pt-2 font-semibold dark:border-slate-600">
              <span class="text-slate-500">Due</span>
              <span class="tabular-nums" :class="due > 0 ? 'text-amber-600' : 'text-emerald-600'">{{ money(due) }}</span>
            </div>
          </div>
        </div>

        <!-- Sticky footer -->
        <div class="sticky bottom-0 -mx-6 -mb-6 flex items-center justify-between gap-3 border-t border-slate-200 bg-white px-6 py-3 dark:border-slate-700 dark:bg-slate-800">
          <div class="text-sm text-slate-500">
            <span class="font-medium text-slate-700 dark:text-slate-200">{{ totalUnits }}</span> unit{{ totalUnits === 1 ? '' : 's' }} ·
            <span class="font-medium text-slate-700 dark:text-slate-200">{{ money(grandTotal) }}</span>
          </div>
          <div class="flex gap-2">
            <button type="button" class="btn-ghost" @click="showModal = false">Cancel</button>
            <button type="submit" class="btn-primary" :disabled="!canSave">{{ saving ? 'Saving…' : 'Save Purchase' }}</button>
          </div>
        </div>
      </form>
    </Modal>

    <InvoiceModal v-if="invoiceId" type="purchase" :id="invoiceId" @close="invoiceId = null" />
  </div>
</template>

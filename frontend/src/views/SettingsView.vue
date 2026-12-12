<script setup>
import { reactive, ref, onMounted } from 'vue'
import api from '../lib/api'

const form = reactive({
  company_name: '', address: '', phone: '', email: '', tax_id: '', currency: 'BDT',
})
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const success = ref(false)

onMounted(async () => {
  try {
    const { data } = await api.get('/settings')
    Object.assign(form, data.data)
  } finally {
    loading.value = false
  }
})

async function submit() {
  error.value = ''
  success.value = false
  if (!form.company_name.trim()) {
    error.value = 'Company name is required'
    return
  }
  saving.value = true
  try {
    await api.put('/settings', { ...form })
    success.value = true
  } catch (e) {
    error.value = e.response?.data?.message || 'Could not save settings'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="mx-auto max-w-2xl">
    <div class="mb-6">
      <h1 class="text-2xl font-bold tracking-tight">Company Settings</h1>
      <p class="mt-0.5 text-sm text-slate-500 dark:text-slate-400">
        Your business details — shown on invoices and reports.
      </p>
    </div>

    <div v-if="loading" class="py-16 text-center text-slate-400">Loading…</div>

    <section v-else class="card p-5 sm:p-6">
      <div v-if="success" class="mb-4 flex items-center gap-2 rounded-lg bg-emerald-50 px-3 py-2 text-sm text-emerald-700 dark:bg-emerald-500/10 dark:text-emerald-300">
        ✓ Settings saved.
      </div>
      <div v-if="error" class="mb-4 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-600 dark:bg-red-500/10">{{ error }}</div>

      <form class="space-y-4" @submit.prevent="submit">
        <div>
          <label class="label">Company name</label>
          <input v-model="form.company_name" class="input" required />
        </div>
        <div>
          <label class="label">Address</label>
          <input v-model="form.address" class="input" placeholder="Street, City, Country" />
        </div>
        <div class="grid gap-4 sm:grid-cols-2">
          <div>
            <label class="label">Phone</label>
            <input v-model="form.phone" class="input" />
          </div>
          <div>
            <label class="label">Email</label>
            <input v-model="form.email" type="email" class="input" />
          </div>
        </div>
        <div class="grid gap-4 sm:grid-cols-2">
          <div>
            <label class="label">Tax ID / VAT number</label>
            <input v-model="form.tax_id" class="input" placeholder="e.g. BIN-123456" />
          </div>
          <div>
            <label class="label">Currency</label>
            <input v-model="form.currency" class="input" maxlength="10" />
          </div>
        </div>
        <div class="flex justify-end">
          <button type="submit" class="btn-primary" :disabled="saving">{{ saving ? 'Saving…' : 'Save settings' }}</button>
        </div>
      </form>
    </section>
  </div>
</template>

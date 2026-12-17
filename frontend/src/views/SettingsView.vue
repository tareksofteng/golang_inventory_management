<script setup>
import { reactive, ref, onMounted } from 'vue'
import api, { assetUrl } from '../lib/api'

const form = reactive({
  company_name: '', logo: '', address: '', city: '', country: '',
  phone: '', email: '', website: '', tax_id: '', reg_no: '',
  currency: 'BDT', invoice_footer: '',
})
const loading = ref(true)
const saving = ref(false)
const uploading = ref(false)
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

async function onLogo(e) {
  const file = e.target.files[0]
  if (!file) return
  uploading.value = true
  error.value = ''
  try {
    const fd = new FormData()
    fd.append('file', file)
    const { data } = await api.post('/uploads', fd, { headers: { 'Content-Type': 'multipart/form-data' } })
    form.logo = data.data.url
  } catch (e) {
    error.value = e.response?.data?.message || 'Logo upload failed'
  } finally {
    uploading.value = false
  }
}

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
  <div class="mx-auto max-w-3xl">
    <div class="mb-6">
      <h1 class="text-2xl font-bold tracking-tight">Company Settings</h1>
      <p class="mt-0.5 text-sm text-slate-500 dark:text-slate-400">
        Your business identity — shown on invoices, reports and the app.
      </p>
    </div>

    <div v-if="loading" class="py-16 text-center text-slate-400">Loading…</div>

    <form v-else class="space-y-5" @submit.prevent="submit">
      <div v-if="success" class="flex items-center gap-2 rounded-lg bg-emerald-50 px-3 py-2 text-sm text-emerald-700 dark:bg-emerald-500/10 dark:text-emerald-300">✓ Settings saved.</div>
      <div v-if="error" class="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-600 dark:bg-red-500/10">{{ error }}</div>

      <!-- Identity + logo -->
      <section class="card p-5 sm:p-6">
        <h2 class="mb-4 text-sm font-semibold uppercase tracking-wide text-slate-400">Company identity</h2>
        <div class="flex flex-col gap-5 sm:flex-row">
          <!-- Logo -->
          <div class="shrink-0">
            <label class="label">Logo</label>
            <div class="flex items-center gap-3">
              <div class="grid h-20 w-20 place-items-center overflow-hidden rounded-xl border border-slate-200 bg-slate-50 dark:border-slate-600 dark:bg-slate-700/40">
                <img v-if="form.logo" :src="assetUrl(form.logo)" alt="logo" class="h-full w-full object-contain" />
                <span v-else class="text-[10px] text-slate-400">No logo</span>
              </div>
              <div class="space-y-1">
                <label class="btn-ghost cursor-pointer text-sm">
                  {{ uploading ? 'Uploading…' : 'Upload logo' }}
                  <input type="file" accept="image/*" class="hidden" @change="onLogo" />
                </label>
                <button v-if="form.logo" type="button" class="block text-xs text-red-500 hover:underline" @click="form.logo = ''">Remove</button>
              </div>
            </div>
          </div>
          <!-- Name -->
          <div class="flex-1 space-y-4">
            <div>
              <label class="label">Company name <span class="text-red-500">*</span></label>
              <input v-model="form.company_name" class="input" required />
            </div>
            <div>
              <label class="label">Website</label>
              <input v-model="form.website" class="input" placeholder="https://company.com" />
            </div>
          </div>
        </div>
      </section>

      <!-- Contact & address -->
      <section class="card p-5 sm:p-6">
        <h2 class="mb-4 text-sm font-semibold uppercase tracking-wide text-slate-400">Contact & address</h2>
        <div class="space-y-4">
          <div>
            <label class="label">Street address</label>
            <input v-model="form.address" class="input" placeholder="Street, building" />
          </div>
          <div class="grid gap-4 sm:grid-cols-2">
            <div><label class="label">City</label><input v-model="form.city" class="input" /></div>
            <div><label class="label">Country</label><input v-model="form.country" class="input" /></div>
          </div>
          <div class="grid gap-4 sm:grid-cols-2">
            <div><label class="label">Phone</label><input v-model="form.phone" class="input" /></div>
            <div><label class="label">Email</label><input v-model="form.email" type="email" class="input" /></div>
          </div>
        </div>
      </section>

      <!-- Legal & financial -->
      <section class="card p-5 sm:p-6">
        <h2 class="mb-4 text-sm font-semibold uppercase tracking-wide text-slate-400">Legal & financial</h2>
        <div class="grid gap-4 sm:grid-cols-3">
          <div><label class="label">Tax ID / VAT no.</label><input v-model="form.tax_id" class="input" placeholder="BIN-123456" /></div>
          <div><label class="label">Registration no.</label><input v-model="form.reg_no" class="input" placeholder="Trade licence" /></div>
          <div><label class="label">Currency</label><input v-model="form.currency" class="input" maxlength="10" /></div>
        </div>
        <div class="mt-4">
          <label class="label">Invoice footer note</label>
          <input v-model="form.invoice_footer" class="input" placeholder="e.g. Thank you for your business" />
        </div>
      </section>

      <div class="flex justify-end">
        <button type="submit" class="btn-primary" :disabled="saving">{{ saving ? 'Saving…' : 'Save settings' }}</button>
      </div>
    </form>
  </div>
</template>

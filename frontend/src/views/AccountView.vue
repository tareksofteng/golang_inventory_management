<script setup>
import { reactive, ref } from 'vue'
import api from '../lib/api'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()

const form = reactive({ current_password: '', new_password: '', confirm: '' })
const saving = ref(false)
const error = ref('')
const success = ref(false)

async function submit() {
  error.value = ''
  success.value = false
  if (form.new_password.length < 6) {
    error.value = 'New password must be at least 6 characters'
    return
  }
  if (form.new_password !== form.confirm) {
    error.value = 'New password and confirmation do not match'
    return
  }
  saving.value = true
  try {
    await api.put('/auth/me/password', {
      current_password: form.current_password,
      new_password: form.new_password,
    })
    success.value = true
    form.current_password = ''
    form.new_password = ''
    form.confirm = ''
  } catch (e) {
    error.value = e.response?.data?.message || 'Could not change password'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="mx-auto max-w-2xl">
    <h1 class="mb-6 text-2xl font-bold tracking-tight">My Account</h1>

    <!-- Profile summary -->
    <section class="card mb-5 flex items-center gap-4 p-5">
      <span class="grid h-14 w-14 place-items-center rounded-full bg-gradient-to-br from-brand-500 to-indigo-700 text-xl font-bold text-white">
        {{ (auth.user?.name || '?').charAt(0).toUpperCase() }}
      </span>
      <div class="min-w-0">
        <div class="truncate text-lg font-semibold">{{ auth.user?.name }}</div>
        <div class="truncate text-sm text-slate-500 dark:text-slate-400">{{ auth.user?.email }}</div>
        <span class="mt-1 inline-block rounded-full bg-brand-50 px-2.5 py-0.5 text-xs font-medium capitalize text-brand-700 dark:bg-brand-600/20 dark:text-brand-200">
          {{ auth.user?.role?.replace('_', ' ') }}
        </span>
      </div>
    </section>

    <!-- Change password -->
    <section class="card p-5 sm:p-6">
      <h2 class="mb-1 font-semibold">Change password</h2>
      <p class="mb-4 text-sm text-slate-500 dark:text-slate-400">Enter your current password to set a new one.</p>

      <div v-if="success" class="mb-4 flex items-center gap-2 rounded-lg bg-emerald-50 px-3 py-2 text-sm text-emerald-700 dark:bg-emerald-500/10 dark:text-emerald-300">
        ✓ Password changed successfully.
      </div>
      <div v-if="error" class="mb-4 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-600 dark:bg-red-500/10">{{ error }}</div>

      <form class="space-y-4" @submit.prevent="submit">
        <div>
          <label class="label">Current password</label>
          <input v-model="form.current_password" type="password" autocomplete="current-password" class="input" required />
        </div>
        <div class="grid gap-4 sm:grid-cols-2">
          <div>
            <label class="label">New password</label>
            <input v-model="form.new_password" type="password" autocomplete="new-password" class="input" required />
          </div>
          <div>
            <label class="label">Confirm new password</label>
            <input v-model="form.confirm" type="password" autocomplete="new-password" class="input" required />
          </div>
        </div>
        <div class="flex justify-end">
          <button type="submit" class="btn-primary" :disabled="saving">{{ saving ? 'Saving…' : 'Update password' }}</button>
        </div>
      </form>
    </section>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const router = useRouter()

const email = ref('admin@inventory.test')
const password = ref('Admin@123')
const showPassword = ref(false)
const error = ref('')
const loading = ref(false)

async function submit() {
  error.value = ''
  loading.value = true
  try {
    await auth.login(email.value, password.value)
    router.push('/dashboard')
  } catch (e) {
    // No e.response means the request never reached the API (backend down /
    // wrong URL), which is the most common cause of a confusing failure.
    if (!e.response) {
      error.value = 'Cannot reach the server. Is the backend running on port 9000?'
    } else {
      error.value = e.response.data?.message || 'Login failed'
    }
  } finally {
    loading.value = false
  }
}

const highlights = [
  { title: 'Inventory & stock control', desc: 'Products, reorder levels, stock adjustments and audit trail' },
  { title: 'Double-entry accounting', desc: 'Journal, trial balance, P&L, balance sheet and VAT summary' },
  { title: 'Sales, purchases & reporting', desc: 'Invoicing, aging, product profit and reorder suggestions' },
]
</script>

<template>
  <div class="grid min-h-screen lg:grid-cols-2">
    <!-- Brand panel (left) -->
    <div class="relative hidden overflow-hidden bg-gradient-to-br from-brand-600 via-brand-700 to-indigo-900 p-12 text-white lg:flex lg:flex-col lg:justify-between">
      <!-- decorative glows -->
      <div class="pointer-events-none absolute -right-24 -top-24 h-80 w-80 rounded-full bg-white/10 blur-2xl" />
      <div class="pointer-events-none absolute -bottom-32 -left-16 h-96 w-96 rounded-full bg-indigo-400/20 blur-3xl" />

      <div class="relative z-10 flex items-center gap-3">
        <span class="grid h-11 w-11 place-items-center rounded-2xl bg-white/15 shadow-lg backdrop-blur">
          <svg class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><path stroke-linecap="round" stroke-linejoin="round" d="m21 7.5-9-5.25L3 7.5m18 0-9 5.25m9-5.25v9l-9 5.25M3 7.5l9 5.25M3 7.5v9l9 5.25m0-9v9" /></svg>
        </span>
        <div class="leading-tight">
          <div class="text-lg font-bold tracking-tight">Inventory ERP</div>
          <div class="text-xs text-white/60">Inventory · Accounting · Reports</div>
        </div>
      </div>

      <div class="relative z-10 max-w-md space-y-8">
        <div>
          <h1 class="text-4xl font-bold leading-tight tracking-tight">Run your whole business from one clean dashboard.</h1>
          <p class="mt-3 text-white/70">Stock, sales, purchasing and real double-entry accounting — in a single, fast platform.</p>
        </div>
        <ul class="space-y-4">
          <li v-for="h in highlights" :key="h.title" class="flex items-start gap-3">
            <span class="mt-0.5 grid h-6 w-6 shrink-0 place-items-center rounded-full bg-white/15">
              <svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="3"><path stroke-linecap="round" stroke-linejoin="round" d="m5 13 4 4L19 7" /></svg>
            </span>
            <div>
              <div class="font-semibold">{{ h.title }}</div>
              <div class="text-sm text-white/60">{{ h.desc }}</div>
            </div>
          </li>
        </ul>
      </div>

      <div class="relative z-10 text-xs text-white/50">© {{ new Date().getFullYear() }} Inventory ERP · All rights reserved</div>
    </div>

    <!-- Sign-in panel (right) -->
    <div class="flex items-center justify-center bg-slate-50 p-6 dark:bg-slate-900 sm:p-10">
      <div class="login-card w-full max-w-sm">
        <!-- Logo (mobile + small screens) -->
        <div class="mb-8 text-center">
          <span class="mx-auto mb-4 grid h-14 w-14 place-items-center rounded-2xl bg-gradient-to-br from-brand-600 to-indigo-700 text-white shadow-lg shadow-brand-600/30">
            <svg class="h-7 w-7" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><path stroke-linecap="round" stroke-linejoin="round" d="m21 7.5-9-5.25L3 7.5m18 0-9 5.25m9-5.25v9l-9 5.25M3 7.5l9 5.25M3 7.5v9l9 5.25m0-9v9" /></svg>
          </span>
          <h2 class="text-2xl font-bold tracking-tight text-slate-800 dark:text-slate-100">Welcome back</h2>
          <p class="mt-1 text-sm text-slate-500 dark:text-slate-400">Sign in to continue to your dashboard</p>
        </div>

        <form class="space-y-4" @submit.prevent="submit">
          <transition name="fade">
            <div v-if="error" class="flex items-start gap-2 rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-600 dark:border-red-500/30 dark:bg-red-500/10">
              <svg class="mt-0.5 h-4 w-4 shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M12 9v3.75m0 3.75h.008M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" /></svg>
              <span>{{ error }}</span>
            </div>
          </transition>

          <div>
            <label class="label">Email address</label>
            <input v-model="email" type="email" autocomplete="username" class="input" placeholder="you@company.com" required />
          </div>

          <div>
            <label class="label">Password</label>
            <div class="relative">
              <input v-model="password" :type="showPassword ? 'text' : 'password'" autocomplete="current-password" class="input pr-10" placeholder="••••••••" required />
              <button type="button" class="absolute inset-y-0 right-0 grid w-10 place-items-center text-slate-400 hover:text-slate-600 dark:hover:text-slate-200" :title="showPassword ? 'Hide' : 'Show'" @click="showPassword = !showPassword">
                <svg v-if="showPassword" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6"><path stroke-linecap="round" stroke-linejoin="round" d="M3.98 8.22A10.48 10.48 0 0 0 1.93 12C3.23 16.34 7.24 19.5 12 19.5c.99 0 1.95-.14 2.86-.39M6.23 6.23A10.45 10.45 0 0 1 12 4.5c4.76 0 8.77 3.16 10.07 7.5a10.52 10.52 0 0 1-4.3 5.27M6.23 6.23 3 3m3.23 3.23 3.65 3.65m7.89 7.89L21 21m-3.23-3.23-3.65-3.65m0 0a3 3 0 1 0-4.24-4.24m4.24 4.24L9.88 9.88" /></svg>
                <svg v-else class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6"><path stroke-linecap="round" stroke-linejoin="round" d="M2.036 12.322a1.012 1.012 0 0 1 0-.639C3.423 7.51 7.36 4.5 12 4.5c4.638 0 8.573 3.007 9.963 7.178.07.207.07.431 0 .639C20.577 16.49 16.64 19.5 12 19.5c-4.638 0-8.573-3.007-9.963-7.178Z" /><path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z" /></svg>
              </button>
            </div>
          </div>

          <button type="submit" class="btn-primary flex w-full items-center justify-center gap-2 py-2.5" :disabled="loading">
            <svg v-if="loading" class="h-4 w-4 animate-spin" viewBox="0 0 24 24" fill="none"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" /><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 0 1 8-8V0C5.37 0 0 5.37 0 12h4z" /></svg>
            {{ loading ? 'Signing in…' : 'Sign in' }}
          </button>
        </form>

        <div class="mt-6 rounded-lg border border-dashed border-slate-200 bg-white px-3 py-2 text-center text-xs text-slate-400 dark:border-slate-700 dark:bg-slate-800">
          Demo access · <span class="font-medium text-slate-500 dark:text-slate-300">admin@inventory.test</span> / Admin@123
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.login-card {
  animation: cardIn 0.5s cubic-bezier(0.16, 1, 0.3, 1) both;
}
@keyframes cardIn {
  from {
    opacity: 0;
    transform: translateY(14px);
  }
}
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.2s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
@media (prefers-reduced-motion: reduce) {
  .login-card {
    animation: none;
  }
}
</style>

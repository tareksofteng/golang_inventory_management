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
    <!-- Brand panel (left) — animated green aurora -->
    <div class="aurora relative hidden overflow-hidden p-12 text-white lg:flex lg:flex-col lg:justify-between">
      <!-- floating light-green orbs -->
      <div class="orb orb-1" />
      <div class="orb orb-2" />
      <div class="orb orb-3" />
      <!-- one-pass sheen on load -->
      <div class="sheen pointer-events-none absolute inset-0" />

      <div class="relative z-10 flex items-center gap-3">
        <span class="grid h-11 w-11 place-items-center rounded-2xl bg-white/15 shadow-lg backdrop-blur">
          <svg class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.7"><path stroke-linecap="round" stroke-linejoin="round" d="m21 7.5-9-5.25L3 7.5m18 0-9 5.25m9-5.25v9l-9 5.25M3 7.5l9 5.25M3 7.5v9l9 5.25m0-9v9" /></svg>
        </span>
        <div class="leading-tight">
          <div class="text-lg font-bold tracking-tight">Inventory ERP</div>
          <div class="text-xs text-white/70">Inventory · Accounting · Reports</div>
        </div>
      </div>

      <div class="relative z-10 max-w-md space-y-8">
        <div>
          <h1 class="text-4xl font-bold leading-tight tracking-tight">Run your whole business from one clean dashboard.</h1>
          <p class="mt-3 text-white/80">Stock, sales, purchasing and real double-entry accounting — in a single, fast platform.</p>
        </div>
        <ul class="space-y-4">
          <li v-for="(h, i) in highlights" :key="h.title" class="feature flex items-start gap-3" :style="{ animationDelay: 0.15 + i * 0.12 + 's' }">
            <span class="mt-0.5 grid h-6 w-6 shrink-0 place-items-center rounded-full bg-white/20 ring-1 ring-white/30">
              <svg class="h-3.5 w-3.5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="3"><path stroke-linecap="round" stroke-linejoin="round" d="m5 13 4 4L19 7" /></svg>
            </span>
            <div>
              <div class="font-semibold">{{ h.title }}</div>
              <div class="text-sm text-white/70">{{ h.desc }}</div>
            </div>
          </li>
        </ul>
      </div>

      <div class="relative z-10 text-xs text-white/60">© {{ new Date().getFullYear() }} Inventory ERP · All rights reserved</div>
    </div>

    <!-- Sign-in panel (right) -->
    <div class="relative flex items-center justify-center overflow-hidden bg-slate-50 p-6 dark:bg-slate-900 sm:p-10">
      <!-- soft green glow behind the card -->
      <div class="pointer-events-none absolute -top-24 right-0 h-72 w-72 rounded-full bg-emerald-400/20 blur-3xl dark:bg-emerald-500/10" />
      <div class="pointer-events-none absolute bottom-0 -left-16 h-72 w-72 rounded-full bg-green-400/20 blur-3xl dark:bg-green-500/10" />

      <div class="login-card relative z-10 w-full max-w-sm">
        <div class="mb-8 text-center">
          <span class="mx-auto mb-4 grid h-14 w-14 place-items-center rounded-2xl bg-gradient-to-br from-emerald-500 to-green-700 text-white shadow-lg shadow-emerald-600/30">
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
            <input v-model="email" type="email" autocomplete="username" class="input login-input" placeholder="you@company.com" required />
          </div>

          <div>
            <label class="label">Password</label>
            <div class="relative">
              <input v-model="password" :type="showPassword ? 'text' : 'password'" autocomplete="current-password" class="input login-input pr-10" placeholder="••••••••" required />
              <button type="button" class="absolute inset-y-0 right-0 grid w-10 place-items-center text-slate-400 hover:text-emerald-600" :title="showPassword ? 'Hide' : 'Show'" @click="showPassword = !showPassword">
                <svg v-if="showPassword" class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6"><path stroke-linecap="round" stroke-linejoin="round" d="M3.98 8.22A10.48 10.48 0 0 0 1.93 12C3.23 16.34 7.24 19.5 12 19.5c.99 0 1.95-.14 2.86-.39M6.23 6.23A10.45 10.45 0 0 1 12 4.5c4.76 0 8.77 3.16 10.07 7.5a10.52 10.52 0 0 1-4.3 5.27M6.23 6.23 3 3m3.23 3.23 3.65 3.65m7.89 7.89L21 21m-3.23-3.23-3.65-3.65m0 0a3 3 0 1 0-4.24-4.24m4.24 4.24L9.88 9.88" /></svg>
                <svg v-else class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="1.6"><path stroke-linecap="round" stroke-linejoin="round" d="M2.036 12.322a1.012 1.012 0 0 1 0-.639C3.423 7.51 7.36 4.5 12 4.5c4.638 0 8.573 3.007 9.963 7.178.07.207.07.431 0 .639C20.577 16.49 16.64 19.5 12 19.5c-4.638 0-8.573-3.007-9.963-7.178Z" /><path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z" /></svg>
              </button>
            </div>
          </div>

          <button type="submit" class="login-btn flex w-full items-center justify-center gap-2 rounded-lg py-2.5 font-semibold text-white shadow-lg shadow-emerald-600/30 transition" :disabled="loading">
            <svg v-if="loading" class="h-4 w-4 animate-spin" viewBox="0 0 24 24" fill="none"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" /><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 0 1 8-8V0C5.37 0 0 5.37 0 12h4z" /></svg>
            {{ loading ? 'Signing in…' : 'Sign in' }}
          </button>
        </form>

        <div class="mt-6 rounded-lg border border-dashed border-emerald-200 bg-emerald-50/60 px-3 py-2 text-center text-xs text-slate-500 dark:border-emerald-500/30 dark:bg-emerald-500/10 dark:text-slate-300">
          Demo access · <span class="font-medium text-emerald-700 dark:text-emerald-300">admin@inventory.test</span> / Admin@123
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* Deep → light green aurora that slowly drifts. */
.aurora {
  background: linear-gradient(130deg, #064e3b 0%, #065f46 35%, #15803d 70%, #047857 100%);
  background-size: 200% 200%;
  animation: auroraShift 16s ease-in-out infinite;
}
@keyframes auroraShift {
  0%, 100% {
    background-position: 0% 50%;
  }
  50% {
    background-position: 100% 50%;
  }
}

/* Floating light-green orbs for depth. */
.orb {
  position: absolute;
  border-radius: 9999px;
  filter: blur(40px);
  opacity: 0.55;
  pointer-events: none;
}
.orb-1 {
  width: 20rem; height: 20rem;
  top: -4rem; right: -4rem;
  background: radial-gradient(circle, #34d399, transparent 70%);
  animation: drift 11s ease-in-out infinite;
}
.orb-2 {
  width: 24rem; height: 24rem;
  bottom: -6rem; left: -5rem;
  background: radial-gradient(circle, #4ade80, transparent 70%);
  animation: drift 15s ease-in-out infinite reverse;
}
.orb-3 {
  width: 15rem; height: 15rem;
  top: 40%; left: 45%;
  background: radial-gradient(circle, #6ee7b7, transparent 70%);
  animation: drift 13s ease-in-out infinite;
}
@keyframes drift {
  0%, 100% { transform: translate(0, 0) scale(1); }
  50% { transform: translate(2rem, -1.5rem) scale(1.12); }
}

/* One-pass sheen across the brand panel on load. */
.sheen {
  background: linear-gradient(105deg, transparent 35%, rgba(255, 255, 255, 0.12) 50%, transparent 65%);
  transform: translateX(-120%);
  animation: sheen 1.8s ease-out 0.3s both;
}
@keyframes sheen {
  to { transform: translateX(120%); }
}

/* Feature rows fade in one after another. */
.feature {
  opacity: 0;
  animation: fadeUp 0.5s ease-out both;
}
@keyframes fadeUp {
  from { opacity: 0; transform: translateY(10px); }
  to { opacity: 1; transform: translateY(0); }
}

/* Card entrance. */
.login-card {
  animation: cardIn 0.55s cubic-bezier(0.16, 1, 0.3, 1) both;
}
@keyframes cardIn {
  from { opacity: 0; transform: translateY(14px); }
}

/* Green sign-in button with hover. */
.login-btn {
  background-image: linear-gradient(to right, #059669, #16a34a);
}
.login-btn:hover:not(:disabled) {
  background-image: linear-gradient(to right, #10b981, #22c55e);
}
.login-btn:disabled {
  opacity: 0.7;
  cursor: default;
}

/* Inputs get a green focus ring to match the theme. */
.login-input:focus {
  outline: none;
  border-color: #10b981;
  box-shadow: 0 0 0 3px rgba(16, 185, 129, 0.25);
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
  .aurora,
  .orb,
  .sheen,
  .feature,
  .login-card {
    animation: none;
  }
  .feature {
    opacity: 1;
  }
}
</style>

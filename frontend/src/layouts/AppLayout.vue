<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import AppSidebar from '@/components/AppSidebar.vue'

const auth = useAuthStore()
const router = useRouter()

async function onLogout() {
  await auth.logout()
  router.push('/login')
}
</script>

<template>
  <div class="min-h-screen flex bg-slate-100 text-slate-900">
    <AppSidebar />
    <div class="flex-1 flex flex-col min-w-0">
      <header class="bg-white border-b border-slate-200 px-6 py-3 flex items-center justify-between">
        <div class="text-sm text-slate-500">Стенд управления защищённым удалённым доступом</div>
        <div class="flex items-center gap-4">
          <span v-if="auth.user" class="text-sm">
            <span class="font-medium">{{ auth.user.username }}</span>
            <span class="text-slate-500"> · {{ auth.user.role }}</span>
          </span>
          <Button label="Выйти" icon="pi pi-sign-out" size="small" severity="secondary" outlined @click="onLogout" />
        </div>
      </header>
      <main class="flex-1 p-6 overflow-auto">
        <router-view />
      </main>
      <Toast />
      <ConfirmDialog />
    </div>
  </div>
</template>

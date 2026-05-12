<script setup lang="ts">
import { computed } from 'vue'
import { useAuthStore } from '@/stores/auth'

interface NavItem { label: string; to: string; icon: string }

const auth = useAuthStore()

const items = computed<NavItem[]>(() => {
  const role = auth.role
  if (role === 'admin') {
    return [
      { label: 'Пользователи', to: '/users', icon: 'pi pi-users' },
      { label: 'Заявки', to: '/access-requests', icon: 'pi pi-inbox' },
      { label: 'VLESS-клиенты', to: '/clients', icon: 'pi pi-shield' },
      { label: 'Политики', to: '/policies', icon: 'pi pi-list' },
      { label: 'Журнал', to: '/audit', icon: 'pi pi-history' },
    ]
  }
  if (role === 'manager') {
    return [
      { label: 'Заявки', to: '/access-requests', icon: 'pi pi-inbox' },
      { label: 'Политики', to: '/policies', icon: 'pi pi-list' },
    ]
  }
  if (role === 'auditor') {
    return [
      { label: 'Заявки', to: '/access-requests', icon: 'pi pi-inbox' },
      { label: 'Политики', to: '/policies', icon: 'pi pi-list' },
      { label: 'Журнал', to: '/audit', icon: 'pi pi-history' },
    ]
  }
  return [
    { label: 'Мой клиент', to: '/my-client', icon: 'pi pi-id-card' },
    { label: 'Мои заявки', to: '/access-requests', icon: 'pi pi-inbox' },
  ]
})
</script>

<template>
  <aside class="w-64 bg-slate-900 text-slate-100 flex flex-col">
    <div class="px-5 py-5 text-lg font-semibold border-b border-slate-800">
      VPN Admin Stand
    </div>
    <nav class="flex-1 p-3 space-y-1">
      <router-link
        v-for="it in items"
        :key="it.to"
        :to="it.to"
        class="flex items-center gap-3 px-3 py-2 rounded hover:bg-slate-800 transition-colors"
        active-class="bg-slate-800 text-white"
      >
        <i :class="it.icon"></i>
        <span>{{ it.label }}</span>
      </router-link>
    </nav>
    <div class="px-3 py-3 text-xs text-slate-500 border-t border-slate-800">
      corp_secured_network_stand
    </div>
  </aside>
</template>

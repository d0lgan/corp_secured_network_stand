<script setup lang="ts">
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
</script>

<template>
  <div class="flex flex-col items-center justify-center py-20">
    <h1 class="text-3xl font-bold mb-2">403</h1>
    <p class="text-slate-600 mb-4">Недостаточно прав для просмотра страницы</p>
    <router-link :to="auth.defaultRoute()" class="text-blue-600 hover:underline">К моим разделам</router-link>
  </div>
</template>

<!--
  Листинг А.14 — экран входа (LoginView.vue)
  Из файла: frontend/src/views/LoginView.vue
  Версия проекта: a5426e9
-->
<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useToast } from 'primevue/usetoast'
import { useAuthStore } from '@/stores/auth'

const username = ref('')
const password = ref('')
const loading = ref(false)
const auth = useAuthStore()
const router = useRouter()
const toast = useToast()

async function onSubmit() {
  if (!username.value || !password.value) {
    toast.add({ severity: 'warn', summary: 'Заполните поля', life: 2500 })
    return
  }
  loading.value = true
  try {
    await auth.login(username.value, password.value)
    router.push(auth.defaultRoute())
  } catch (err: any) {
    const msg = err?.response?.data?.error ?? 'Ошибка входа'
    toast.add({ severity: 'error', summary: 'Не удалось войти', detail: msg, life: 4000 })
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="w-full max-w-sm">
    <Card>
      <template #title>
        <div class="text-center">Вход в систему</div>
      </template>
      <template #content>
        <form class="flex flex-col gap-3" @submit.prevent="onSubmit">
          <div class="flex flex-col gap-1">
            <label class="text-sm">Логин</label>
            <InputText v-model="username" autofocus autocomplete="username" />
          </div>
          <div class="flex flex-col gap-1">
            <label class="text-sm">Пароль</label>
            <Password v-model="password" :feedback="false" toggle-mask input-class="w-full" class="w-full" />
          </div>
          <Button label="Войти" type="submit" :loading="loading" class="mt-2" />
          <p class="text-xs text-slate-500 text-center mt-2">
            По умолчанию <code>admin</code> / <code>admin</code>
          </p>
        </form>
      </template>
    </Card>
  </div>
</template>

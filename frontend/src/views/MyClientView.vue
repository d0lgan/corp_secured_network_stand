<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useToast } from 'primevue/usetoast'
import { xray } from '@/api'
import type { XrayClient } from '@/types/api'

const client = ref<XrayClient | null>(null)
const loading = ref(false)
const qrUrl = ref<string | null>(null)
const router = useRouter()
const toast = useToast()

async function load() {
  loading.value = true
  try {
    client.value = await xray.mine()
    if (client.value && client.value.status === 'active') {
      qrUrl.value = await xray.getQrBlob(client.value.id)
    }
  } catch (err: any) {
    toast.add({ severity: 'error', summary: 'Ошибка', detail: err?.response?.data?.error, life: 4000 })
  } finally {
    loading.value = false
  }
}

async function copyUrl() {
  if (!client.value?.subscription_url) return
  await navigator.clipboard.writeText(client.value.subscription_url)
  toast.add({ severity: 'success', summary: 'Скопировано', life: 1500 })
}

function goToRequests() {
  router.push('/access-requests')
}

onMounted(load)
</script>

<template>
  <div>
    <h2 class="text-xl font-semibold mb-4">Мой VPN-клиент</h2>
    <div v-if="loading" class="text-slate-500">Загрузка…</div>

    <Card v-else-if="!client" class="max-w-xl">
      <template #title>Клиент ещё не выпущен</template>
      <template #content>
        <p class="text-slate-600 mb-4">
          Администратор пока не выпустил для вас VLESS-клиента.
          Создайте заявку на доступ — после её одобрения администратор выпустит конфигурацию.
        </p>
        <Button label="Создать заявку на доступ" icon="pi pi-plus" @click="goToRequests" />
      </template>
    </Card>

    <Card v-else-if="client.status === 'revoked'" class="max-w-xl bg-slate-200">
      <template #title>Доступ отозван</template>
      <template #content>
        <p>Ваш VLESS-клиент был отозван администратором. Для возобновления доступа обратитесь в IT.</p>
      </template>
    </Card>

    <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-6 max-w-5xl">
      <Card>
        <template #title>QR-код для импорта</template>
        <template #content>
          <div class="flex justify-center">
            <img v-if="qrUrl" :src="qrUrl" alt="QR" class="w-72 h-72 border" />
          </div>
        </template>
      </Card>
      <Card>
        <template #title>Subscription URL</template>
        <template #content>
          <div class="flex flex-col gap-3">
            <Textarea :model-value="client.subscription_url" readonly rows="5" class="w-full font-mono text-xs" />
            <Button label="Скопировать" icon="pi pi-copy" outlined @click="copyUrl" />
            <div class="text-sm text-slate-600">
              <p class="font-medium mb-1">Где использовать:</p>
              <ul class="list-disc list-inside space-y-1">
                <li><a class="text-blue-600 hover:underline" href="https://github.com/2dust/v2rayN" target="_blank">v2rayN (Windows)</a></li>
                <li><a class="text-blue-600 hover:underline" href="https://github.com/MatsuriDayo/NekoBoxForAndroid" target="_blank">NekoBox (Android)</a></li>
                <li><a class="text-blue-600 hover:underline" href="https://hiddify.com" target="_blank">Hiddify (iOS/macOS)</a></li>
              </ul>
            </div>
          </div>
        </template>
      </Card>
    </div>
  </div>
</template>

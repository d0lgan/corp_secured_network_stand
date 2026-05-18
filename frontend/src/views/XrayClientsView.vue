<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useToast } from 'primevue/usetoast'
import { useConfirm } from 'primevue/useconfirm'
import { xray, users as usersApi, policies as policiesApi } from '@/api'
import type { Policy, User, XrayClient } from '@/types/api'

const rows = ref<XrayClient[]>([])
const allUsers = ref<User[]>([])
const loading = ref(false)
const issueDialog = ref(false)
const qrDialog = ref(false)
const issuing = ref(false)
const selectedUserId = ref<string | null>(null)
const selectedPolicyId = ref<number | null>(null)
const policyOptions = ref<{ label: string; value: number }[]>([])
const qrUrl = ref<string | null>(null)
const subUrl = ref('')
const toast = useToast()
const confirm = useConfirm()

const candidates = computed(() => {
  const haveActive = new Set(
    rows.value.filter((c) => c.status === 'active' && c.user_id).map((c) => c.user_id as string),
  )
  return allUsers.value
    .filter((u) => u.status === 'active' && u.role === 'user' && !haveActive.has(u.id))
    .map((u) => ({ label: `${u.username} (${u.department || '—'})`, value: u.id }))
})

async function refresh() {
  loading.value = true
  try {
    rows.value = await xray.list()
  } catch (err: any) {
    toast.add({ severity: 'error', summary: 'Ошибка', detail: err?.response?.data?.error, life: 4000 })
  } finally {
    loading.value = false
  }
}

async function openIssue() {
  try {
    allUsers.value = await usersApi.list()
  } catch (_) { /* ignore */ }
  try {
    const list = await policiesApi.list()
    policyOptions.value = list.map((p: Policy) => ({ label: p.name, value: p.id }))
  } catch (_) {
    policyOptions.value = []
  }
  selectedUserId.value = null
  selectedPolicyId.value = null
  issueDialog.value = true
}

async function issue() {
  if (!selectedUserId.value) return
  issuing.value = true
  try {
    await xray.issue(
      selectedUserId.value,
      selectedPolicyId.value ? { policy_id: selectedPolicyId.value } : {},
    )
    toast.add({ severity: 'success', summary: 'Клиент выпущен', life: 2500 })
    issueDialog.value = false
    await refresh()
  } catch (err: any) {
    toast.add({ severity: 'error', summary: 'Ошибка', detail: err?.response?.data?.error, life: 4000 })
  } finally {
    issuing.value = false
  }
}

async function showQr(c: XrayClient) {
  try {
    subUrl.value = await xray.getUrl(c.id)
    qrUrl.value = await xray.getQrBlob(c.id)
    qrDialog.value = true
  } catch (err: any) {
    toast.add({ severity: 'error', summary: 'Ошибка', detail: err?.response?.data?.error, life: 4000 })
  }
}

function revoke(c: XrayClient) {
  confirm.require({
    message: `Отозвать VLESS-клиента для ${c.username}?`,
    header: 'Подтверждение',
    acceptClass: 'p-button-danger',
    accept: async () => {
      try {
        await xray.revoke(c.id)
        toast.add({ severity: 'success', summary: 'Отозван', life: 2000 })
        await refresh()
      } catch (err: any) {
        toast.add({ severity: 'error', summary: 'Ошибка', detail: err?.response?.data?.error, life: 4000 })
      }
    },
  })
}

async function copySub() {
  if (!subUrl.value) return
  await navigator.clipboard.writeText(subUrl.value)
  toast.add({ severity: 'success', summary: 'Скопировано', life: 1500 })
}

function trunc(s: string, n = 8) {
  return s ? s.slice(0, n) + '…' : ''
}

onMounted(refresh)
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-4">
      <h2 class="text-xl font-semibold">VLESS-клиенты</h2>
      <Button label="Выпустить клиента" icon="pi pi-plus" @click="openIssue" />
    </div>

    <DataTable :value="rows" :loading="loading" striped-rows>
      <Column field="username" header="Пользователь" />
      <Column header="client_uuid">
        <template #body="{ data }">
          <code class="text-xs">{{ trunc(data.client_uuid, 8) }}</code>
        </template>
      </Column>
      <Column field="email" header="Email" />
      <Column header="Статус">
        <template #body="{ data }">
          <Tag :severity="data.status === 'active' ? 'success' : 'danger'" :value="data.status" />
        </template>
      </Column>
      <Column field="issued_at" header="Выпущен">
        <template #body="{ data }">
          {{ new Date(data.issued_at).toLocaleString('ru-RU') }}
        </template>
      </Column>
      <Column field="revoked_at" header="Отозван">
        <template #body="{ data }">
          {{ data.revoked_at ? new Date(data.revoked_at).toLocaleString('ru-RU') : '—' }}
        </template>
      </Column>
      <Column header="Действия">
        <template #body="{ data }">
          <div v-if="data.status === 'active'" class="flex gap-2">
            <Button size="small" outlined label="QR / URL" icon="pi pi-qrcode" @click="showQr(data)" />
            <Button size="small" severity="danger" outlined label="Отозвать" @click="revoke(data)" />
          </div>
        </template>
      </Column>
    </DataTable>

    <Dialog v-model:visible="issueDialog" header="Выпустить VLESS-клиента" modal style="width: 32rem">
      <div class="flex flex-col gap-3">
        <p class="text-sm text-slate-600">Выберите активного пользователя:</p>
        <Dropdown v-model="selectedUserId" :options="candidates" option-label="label" option-value="value" placeholder="Пользователь" filter />
        <p class="text-sm text-slate-600 mt-2">Политика доступа (опционально):</p>
        <Dropdown v-model="selectedPolicyId" :options="policyOptions" option-label="label" option-value="value" placeholder="Без политики" show-clear />
      </div>
      <template #footer>
        <Button label="Отмена" severity="secondary" outlined @click="issueDialog = false" />
        <Button label="Выпустить" :loading="issuing" :disabled="!selectedUserId" @click="issue" />
      </template>
    </Dialog>

    <Dialog v-model:visible="qrDialog" header="VLESS-клиент" modal style="width: 36rem">
      <div class="flex flex-col items-center gap-4">
        <img v-if="qrUrl" :src="qrUrl" alt="QR" class="w-72 h-72 border" />
        <Textarea :model-value="subUrl" readonly rows="4" class="w-full font-mono text-xs" />
        <Button label="Скопировать URL" icon="pi pi-copy" outlined @click="copySub" />
      </div>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, reactive } from 'vue'
import { useToast } from 'primevue/usetoast'
import { useConfirm } from 'primevue/useconfirm'
import { access } from '@/api'
import { useAuthStore } from '@/stores/auth'
import type { AccessRequest } from '@/types/api'

const auth = useAuthStore()
const rows = ref<AccessRequest[]>([])
const loading = ref(false)
const dialog = ref(false)
const saving = ref(false)
const statusFilter = ref<string | null>(null)
const toast = useToast()
const confirm = useConfirm()

const form = reactive({
  purpose: '',
  resources: '',
  valid_from: null as Date | null,
  valid_until: null as Date | null,
})

const statusOptions = [
  { label: 'Все', value: null },
  { label: 'pending', value: 'pending' },
  { label: 'approved', value: 'approved' },
  { label: 'rejected', value: 'rejected' },
  { label: 'expired', value: 'expired' },
]

async function refresh() {
  loading.value = true
  try {
    rows.value = await access.list(statusFilter.value ?? undefined)
  } catch (err: any) {
    toast.add({ severity: 'error', summary: 'Ошибка', detail: err?.response?.data?.error, life: 4000 })
  } finally {
    loading.value = false
  }
}

function openCreate() {
  Object.assign(form, { purpose: '', resources: '', valid_from: null, valid_until: null })
  dialog.value = true
}

async function save() {
  saving.value = true
  try {
    const resources = form.resources.split(',').map((s) => s.trim()).filter(Boolean)
    await access.create({
      purpose: form.purpose,
      requested_resources: resources,
      valid_from: form.valid_from?.toISOString(),
      valid_until: form.valid_until?.toISOString(),
    })
    toast.add({ severity: 'success', summary: 'Заявка создана', life: 2500 })
    dialog.value = false
    await refresh()
  } catch (err: any) {
    toast.add({ severity: 'error', summary: 'Ошибка', detail: err?.response?.data?.error, life: 4000 })
  } finally {
    saving.value = false
  }
}

function approve(r: AccessRequest) {
  confirm.require({
    message: 'Согласовать заявку?',
    header: 'Подтверждение',
    accept: async () => {
      try {
        await access.approve(r.id)
        toast.add({ severity: 'success', summary: 'Согласовано', life: 2000 })
        await refresh()
      } catch (err: any) {
        toast.add({ severity: 'error', summary: 'Ошибка', detail: err?.response?.data?.error, life: 4000 })
      }
    },
  })
}

function reject(r: AccessRequest) {
  confirm.require({
    message: 'Отклонить заявку?',
    header: 'Подтверждение',
    acceptClass: 'p-button-danger',
    accept: async () => {
      try {
        await access.reject(r.id)
        toast.add({ severity: 'success', summary: 'Отклонено', life: 2000 })
        await refresh()
      } catch (err: any) {
        toast.add({ severity: 'error', summary: 'Ошибка', detail: err?.response?.data?.error, life: 4000 })
      }
    },
  })
}

function statusSeverity(s: string): string {
  if (s === 'approved') return 'success'
  if (s === 'pending') return 'warn'
  if (s === 'rejected' || s === 'expired') return 'danger'
  return 'secondary'
}

const canApprove = ['admin', 'manager']

onMounted(refresh)
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-4 gap-3">
      <h2 class="text-xl font-semibold">Заявки на доступ</h2>
      <div class="flex items-center gap-3">
        <Dropdown
          v-model="statusFilter"
          :options="statusOptions"
          option-label="label"
          option-value="value"
          placeholder="Фильтр по статусу"
          @change="refresh"
        />
        <Button label="Создать заявку" icon="pi pi-plus" @click="openCreate" />
      </div>
    </div>

    <DataTable :value="rows" :loading="loading" striped-rows>
      <Column field="purpose" header="Цель" />
      <Column header="Ресурсы">
        <template #body="{ data }">
          <span v-for="r in (data.requested_resources ?? [])" :key="r" class="inline-block bg-slate-200 rounded px-2 py-0.5 text-xs mr-1">{{ r }}</span>
        </template>
      </Column>
      <Column header="Период">
        <template #body="{ data }">
          <span v-if="data.valid_from && data.valid_until">
            {{ new Date(data.valid_from).toLocaleDateString('ru-RU') }} – {{ new Date(data.valid_until).toLocaleDateString('ru-RU') }}
          </span>
        </template>
      </Column>
      <Column header="Статус">
        <template #body="{ data }">
          <Tag :severity="statusSeverity(data.status)" :value="data.status" />
        </template>
      </Column>
      <Column field="created_at" header="Создана">
        <template #body="{ data }">
          {{ new Date(data.created_at).toLocaleString('ru-RU') }}
        </template>
      </Column>
      <Column header="Действия">
        <template #body="{ data }">
          <div v-if="data.status === 'pending' && canApprove.includes(auth.role ?? '')" class="flex gap-2">
            <Button size="small" severity="success" outlined label="Согласовать" @click="approve(data)" />
            <Button size="small" severity="danger" outlined label="Отклонить" @click="reject(data)" />
          </div>
        </template>
      </Column>
    </DataTable>

    <Dialog v-model:visible="dialog" header="Новая заявка" modal style="width: 36rem">
      <div class="flex flex-col gap-3">
        <div class="flex flex-col gap-1">
          <label class="text-sm">Цель</label>
          <Textarea v-model="form.purpose" rows="3" />
        </div>
        <div class="flex flex-col gap-1">
          <label class="text-sm">Ресурсы (через запятую)</label>
          <InputText v-model="form.resources" placeholder="10.0.0.0/24, 192.168.1.0/24" />
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div class="flex flex-col gap-1">
            <label class="text-sm">С</label>
            <Calendar v-model="form.valid_from" show-time hour-format="24" />
          </div>
          <div class="flex flex-col gap-1">
            <label class="text-sm">По</label>
            <Calendar v-model="form.valid_until" show-time hour-format="24" />
          </div>
        </div>
      </div>
      <template #footer>
        <Button label="Отмена" severity="secondary" outlined @click="dialog = false" />
        <Button label="Создать" :loading="saving" @click="save" />
      </template>
    </Dialog>
  </div>
</template>

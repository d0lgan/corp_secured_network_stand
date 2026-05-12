<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useToast } from 'primevue/usetoast'
import { audit } from '@/api'
import type { AuditEvent } from '@/types/api'

const rows = ref<AuditEvent[]>([])
const total = ref(0)
const loading = ref(false)
const detailDialog = ref(false)
const detailEvent = ref<AuditEvent | null>(null)
const toast = useToast()

const filter = reactive({
  event_type: '' as string | null,
  actor: '',
  from: null as Date | null,
  to: null as Date | null,
})

const lazy = reactive({ first: 0, rows: 50 })

const eventTypeOptions = [
  { label: 'Все', value: null },
  { label: 'login_success', value: 'login_success' },
  { label: 'login_failed', value: 'login_failed' },
  { label: 'user_created', value: 'user_created' },
  { label: 'user_updated', value: 'user_updated' },
  { label: 'user_deleted', value: 'user_deleted' },
  { label: 'access_requested', value: 'access_requested' },
  { label: 'access_approved', value: 'access_approved' },
  { label: 'access_rejected', value: 'access_rejected' },
  { label: 'client_created', value: 'client_created' },
  { label: 'client_revoked', value: 'client_revoked' },
  { label: 'config_downloaded', value: 'config_downloaded' },
]

async function load() {
  loading.value = true
  try {
    const res = await audit.list({
      event_type: filter.event_type || undefined,
      actor: filter.actor || undefined,
      from: filter.from?.toISOString(),
      to: filter.to?.toISOString(),
      limit: lazy.rows,
      offset: lazy.first,
    })
    rows.value = res.events
    total.value = res.total
  } catch (err: any) {
    toast.add({ severity: 'error', summary: 'Ошибка', detail: err?.response?.data?.error, life: 4000 })
  } finally {
    loading.value = false
  }
}

function onPage(e: any) {
  lazy.first = e.first
  lazy.rows = e.rows
  load()
}

function applyFilters() {
  lazy.first = 0
  load()
}

function resetFilters() {
  filter.event_type = null
  filter.actor = ''
  filter.from = null
  filter.to = null
  applyFilters()
}

function showDetails(e: AuditEvent) {
  detailEvent.value = e
  detailDialog.value = true
}

function eventSeverity(t: string): string {
  if (t.endsWith('_failed') || t.endsWith('_rejected') || t.endsWith('_revoked')) return 'danger'
  if (t.endsWith('_success') || t.endsWith('_approved') || t.endsWith('_created')) return 'success'
  return 'info'
}

function trunc(s: string | null | undefined, n = 8) {
  return s ? s.slice(0, n) + '…' : '—'
}

onMounted(load)
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-4 gap-3 flex-wrap">
      <h2 class="text-xl font-semibold">Журнал событий</h2>
      <div class="flex items-center gap-2 flex-wrap">
        <Dropdown
          v-model="filter.event_type"
          :options="eventTypeOptions"
          option-label="label"
          option-value="value"
          placeholder="Тип события"
          class="w-52"
        />
        <InputText v-model="filter.actor" placeholder="Actor (username)" />
        <Calendar v-model="filter.from" placeholder="С" show-time hour-format="24" />
        <Calendar v-model="filter.to" placeholder="По" show-time hour-format="24" />
        <Button label="Применить" icon="pi pi-filter" @click="applyFilters" />
        <Button label="Сброс" icon="pi pi-times" severity="secondary" outlined @click="resetFilters" />
        <Button icon="pi pi-refresh" outlined @click="load" />
      </div>
    </div>

    <DataTable
      :value="rows"
      :loading="loading"
      striped-rows
      lazy
      paginator
      :rows="lazy.rows"
      :first="lazy.first"
      :total-records="total"
      :rows-per-page-options="[20, 50, 100, 200]"
      @page="onPage"
    >
      <Column header="Время">
        <template #body="{ data }">{{ new Date(data.event_time).toLocaleString('ru-RU') }}</template>
      </Column>
      <Column field="actor" header="Actor" />
      <Column header="Тип события">
        <template #body="{ data }">
          <Tag :severity="eventSeverity(data.event_type)" :value="data.event_type" />
        </template>
      </Column>
      <Column field="result" header="Результат" />
      <Column header="Target user">
        <template #body="{ data }"><code class="text-xs">{{ trunc(data.target_user_id) }}</code></template>
      </Column>
      <Column header="">
        <template #body="{ data }">
          <Button size="small" outlined label="Подробнее" @click="showDetails(data)" />
        </template>
      </Column>
    </DataTable>

    <Dialog v-model:visible="detailDialog" header="Детали события" modal style="width: 40rem">
      <pre v-if="detailEvent" class="text-xs bg-slate-900 text-slate-100 p-3 rounded overflow-auto">{{ JSON.stringify(detailEvent, null, 2) }}</pre>
    </Dialog>
  </div>
</template>

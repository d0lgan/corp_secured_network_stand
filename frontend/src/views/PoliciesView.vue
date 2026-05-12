<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useToast } from 'primevue/usetoast'
import { policies } from '@/api'
import { useAuthStore } from '@/stores/auth'
import type { Policy } from '@/types/api'

const rows = ref<Policy[]>([])
const loading = ref(false)
const dialog = ref(false)
const saving = ref(false)
const auth = useAuthStore()
const toast = useToast()

const form = reactive({ name: '', networks: '', description: '' })

async function refresh() {
  loading.value = true
  try {
    rows.value = await policies.list()
  } catch (err: any) {
    toast.add({ severity: 'error', summary: 'Ошибка', detail: err?.response?.data?.error, life: 4000 })
  } finally {
    loading.value = false
  }
}

function openCreate() {
  Object.assign(form, { name: '', networks: '', description: '' })
  dialog.value = true
}

async function save() {
  saving.value = true
  try {
    await policies.create({
      name: form.name,
      allowed_networks: form.networks.split(',').map((s) => s.trim()).filter(Boolean),
      description: form.description,
    })
    toast.add({ severity: 'success', summary: 'Политика создана', life: 2500 })
    dialog.value = false
    await refresh()
  } catch (err: any) {
    toast.add({ severity: 'error', summary: 'Ошибка', detail: err?.response?.data?.error, life: 4000 })
  } finally {
    saving.value = false
  }
}

onMounted(refresh)
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-4">
      <h2 class="text-xl font-semibold">Политики доступа</h2>
      <Button v-if="auth.isAdmin" label="Добавить" icon="pi pi-plus" @click="openCreate" />
    </div>

    <DataTable :value="rows" :loading="loading" striped-rows>
      <Column field="name" header="Название" />
      <Column header="Сети">
        <template #body="{ data }">
          <span
            v-for="n in (data.allowed_networks ?? [])"
            :key="n"
            class="inline-block bg-slate-200 rounded px-2 py-0.5 text-xs mr-1 font-mono"
          >{{ n }}</span>
        </template>
      </Column>
      <Column field="description" header="Описание" />
    </DataTable>

    <Dialog v-model:visible="dialog" header="Новая политика" modal style="width: 32rem">
      <div class="flex flex-col gap-3">
        <div class="flex flex-col gap-1">
          <label class="text-sm">Название</label>
          <InputText v-model="form.name" />
        </div>
        <div class="flex flex-col gap-1">
          <label class="text-sm">Сети (через запятую)</label>
          <InputText v-model="form.networks" placeholder="10.0.0.0/8, 172.16.0.0/12" />
        </div>
        <div class="flex flex-col gap-1">
          <label class="text-sm">Описание</label>
          <Textarea v-model="form.description" rows="3" />
        </div>
      </div>
      <template #footer>
        <Button label="Отмена" severity="secondary" outlined @click="dialog = false" />
        <Button label="Создать" :loading="saving" @click="save" />
      </template>
    </Dialog>
  </div>
</template>

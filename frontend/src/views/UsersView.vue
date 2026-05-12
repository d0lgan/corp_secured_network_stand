<script setup lang="ts">
import { onMounted, ref, reactive } from 'vue'
import { useToast } from 'primevue/usetoast'
import { useConfirm } from 'primevue/useconfirm'
import { users as usersApi } from '@/api'
import type { User } from '@/types/api'

const rows = ref<User[]>([])
const loading = ref(false)
const dialog = ref(false)
const saving = ref(false)
const toast = useToast()
const confirm = useConfirm()

const form = reactive({
  username: '',
  email: '',
  password: '',
  role: 'user',
  department: '',
})

const roleOptions = [
  { label: 'admin', value: 'admin' },
  { label: 'manager', value: 'manager' },
  { label: 'auditor', value: 'auditor' },
  { label: 'user', value: 'user' },
]

async function refresh() {
  loading.value = true
  try {
    rows.value = await usersApi.list()
  } catch (err: any) {
    toast.add({ severity: 'error', summary: 'Ошибка', detail: err?.response?.data?.error, life: 4000 })
  } finally {
    loading.value = false
  }
}

function openCreate() {
  Object.assign(form, { username: '', email: '', password: '', role: 'user', department: '' })
  dialog.value = true
}

async function save() {
  saving.value = true
  try {
    await usersApi.create({ ...form })
    toast.add({ severity: 'success', summary: 'Пользователь создан', life: 2500 })
    dialog.value = false
    await refresh()
  } catch (err: any) {
    toast.add({ severity: 'error', summary: 'Ошибка', detail: err?.response?.data?.error, life: 4000 })
  } finally {
    saving.value = false
  }
}

function toggleStatus(u: User) {
  const next = u.status === 'active' ? 'suspended' : 'active'
  confirm.require({
    message: `Сменить статус пользователя ${u.username} на "${next}"?`,
    header: 'Подтверждение',
    accept: async () => {
      try {
        await usersApi.updateStatus(u.id, next)
        toast.add({ severity: 'success', summary: 'Статус обновлён', life: 2000 })
        await refresh()
      } catch (err: any) {
        toast.add({ severity: 'error', summary: 'Ошибка', detail: err?.response?.data?.error, life: 4000 })
      }
    },
  })
}

function statusSeverity(s: string): string {
  if (s === 'active') return 'success'
  if (s === 'suspended') return 'warn'
  return 'danger'
}

onMounted(refresh)
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-4">
      <h2 class="text-xl font-semibold">Пользователи</h2>
      <Button label="Добавить" icon="pi pi-plus" @click="openCreate" />
    </div>

    <DataTable :value="rows" :loading="loading" striped-rows>
      <Column field="username" header="Логин" />
      <Column field="email" header="Email" />
      <Column field="role" header="Роль" />
      <Column field="department" header="Отдел" />
      <Column header="Статус">
        <template #body="{ data }">
          <Tag :severity="statusSeverity(data.status)" :value="data.status" />
        </template>
      </Column>
      <Column field="created_at" header="Создан">
        <template #body="{ data }">
          {{ new Date(data.created_at).toLocaleString('ru-RU') }}
        </template>
      </Column>
      <Column header="Действия">
        <template #body="{ data }">
          <Button
            size="small"
            severity="secondary"
            outlined
            :label="data.status === 'active' ? 'Заблокировать' : 'Активировать'"
            @click="toggleStatus(data)"
          />
        </template>
      </Column>
    </DataTable>

    <Dialog v-model:visible="dialog" header="Новый пользователь" modal style="width: 32rem">
      <div class="flex flex-col gap-3">
        <div class="flex flex-col gap-1">
          <label class="text-sm">Логин</label>
          <InputText v-model="form.username" />
        </div>
        <div class="flex flex-col gap-1">
          <label class="text-sm">Email</label>
          <InputText v-model="form.email" />
        </div>
        <div class="flex flex-col gap-1">
          <label class="text-sm">Пароль</label>
          <Password v-model="form.password" :feedback="false" toggle-mask input-class="w-full" class="w-full" />
        </div>
        <div class="flex flex-col gap-1">
          <label class="text-sm">Роль</label>
          <Dropdown v-model="form.role" :options="roleOptions" option-label="label" option-value="value" />
        </div>
        <div class="flex flex-col gap-1">
          <label class="text-sm">Отдел</label>
          <InputText v-model="form.department" />
        </div>
      </div>
      <template #footer>
        <Button label="Отмена" severity="secondary" outlined @click="dialog = false" />
        <Button label="Создать" :loading="saving" @click="save" />
      </template>
    </Dialog>
  </div>
</template>

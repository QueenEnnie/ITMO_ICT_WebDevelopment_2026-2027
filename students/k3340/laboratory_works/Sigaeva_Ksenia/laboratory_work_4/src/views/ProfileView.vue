<script setup>
import { inject, reactive, ref, watch } from 'vue'
import { auth, apiError, request } from '../api'

const notify = inject('notify')
const profile = reactive({ username: '', name: '' })
const passwords = reactive({ current_password: '', new_password: '' })
const busy = ref(false)
const passwordBusy = ref(false)
watch(
  () => auth.user,
  (user) => {
    profile.username = user?.username || ''
    profile.name = user?.name || ''
  },
  { immediate: true },
)

async function saveProfile() {
  busy.value = true
  try {
    auth.user = await request('/api/auth/me', { method: 'PATCH', body: { ...profile } })
    notify('Данные профиля обновлены')
  } catch (e) {
    notify(apiError(e), 'error')
  } finally {
    busy.value = false
  }
}

async function changePassword() {
  passwordBusy.value = true
  try {
    await request('/api/auth/password', { method: 'POST', body: { ...passwords } })
    passwords.current_password = ''
    passwords.new_password = ''
    notify('Пароль изменён')
  } catch (e) {
    notify(apiError(e), 'error')
  } finally {
    passwordBusy.value = false
  }
}
</script>

<template>
  <h1 class="page-title">Профиль</h1>
  <p class="page-subtitle">Роль назначает администратор.</p>
  <v-row>
    <v-col cols="12" md="6">
      <v-card class="surface-card pa-6 mb-5">
        <h2 class="section-title mb-5">Личные данные</h2>
        <v-form @submit.prevent="saveProfile">
          <v-text-field
            v-model="profile.name"
            label="Имя"
            variant="outlined"
            required
            class="mb-2"
          />
          <v-text-field
            v-model="profile.username"
            label="Логин"
            variant="outlined"
            required
            class="mb-2"
          />
          <v-btn type="submit" color="primary" :loading="busy">Сохранить</v-btn>
        </v-form>
      </v-card>
    </v-col>
    <v-col cols="12" md="6">
      <v-card class="surface-card pa-6">
        <h2 class="section-title mb-5">Смена пароля</h2>
        <v-form @submit.prevent="changePassword">
          <v-text-field
            v-model="passwords.current_password"
            label="Текущий пароль"
            type="password"
            variant="outlined"
            required
            class="mb-2"
          />
          <v-text-field
            v-model="passwords.new_password"
            label="Новый пароль — от 8 символов"
            type="password"
            variant="outlined"
            required
            class="mb-2"
          />
          <v-btn type="submit" color="primary" :loading="passwordBusy">
            Изменить пароль
          </v-btn>
        </v-form>
      </v-card>
    </v-col>
  </v-row>
</template>

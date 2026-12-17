<script setup>
import { computed, inject, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { apiError, loadUser, request, setToken } from '../api'

const route = useRoute()
const router = useRouter()
const notify = inject('notify')
const registerMode = computed(() => route.path === '/register')
const form = reactive({ username: '', name: '', password: '' })
const busy = ref(false)
const error = ref('')

async function submit() {
  error.value = ''
  if (
    !form.username.trim() ||
    !form.password ||
    (registerMode.value && !form.name.trim())
  ) {
    error.value = 'Заполните все поля'
    return
  }
  if (registerMode.value && form.password.length < 8) {
    error.value = 'Пароль должен содержать не менее 8 символов'
    return
  }
  busy.value = true
  try {
    if (registerMode.value) {
      await request('/api/auth/register', { method: 'POST', body: { ...form } })
      form.password = ''
      await router.push('/login')
      notify('Аккаунт создан. Теперь войдите.')
    } else {
      const result = await request('/api/auth/login', {
        method: 'POST',
        body: { username: form.username, password: form.password },
      })
      setToken(result.token)
      await loadUser()
      await router.push('/')
    }
  } catch (e) {
    error.value = apiError(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="auth-card">
    <div class="auth-brand">
      Тираж
      <span class="muted" style="font-size: 15px; font-weight: 500">
        / рабочая система
      </span>
    </div>
    <v-card class="surface-card pa-6 pa-sm-8">
      <div class="eyebrow">{{ registerMode ? 'Новый аккаунт' : 'С возвращением' }}</div>
      <h1 class="page-title" style="font-size: 30px">
        {{ registerMode ? 'Регистрация' : 'Вход в систему' }}
      </h1>
      <p class="muted mb-6">
        {{
          registerMode
            ? 'Создайте аккаунт читателя для просмотра данных.'
            : 'Войдите, чтобы работать с газетами и распределением.'
        }}
      </p>
      <v-alert v-if="error" type="error" variant="tonal" class="mb-5">
        {{ error }}
      </v-alert>
      <v-form @submit.prevent="submit">
        <v-text-field
          v-model="form.username"
          label="Логин"
          autocomplete="username"
          variant="outlined"
          density="comfortable"
          class="mb-2"
        />
        <v-text-field
          v-if="registerMode"
          v-model="form.name"
          label="Ваше имя"
          autocomplete="name"
          variant="outlined"
          density="comfortable"
          class="mb-2"
        />
        <v-text-field
          v-model="form.password"
          label="Пароль"
          type="password"
          :autocomplete="registerMode ? 'new-password' : 'current-password'"
          variant="outlined"
          density="comfortable"
          class="mb-2"
        />
        <v-btn type="submit" color="primary" block size="large" :loading="busy">
          {{ registerMode ? 'Зарегистрироваться' : 'Войти' }}
        </v-btn>
      </v-form>
      <div class="text-center mt-6">
        <span class="muted">
          {{ registerMode ? 'Уже есть аккаунт?' : 'Ещё нет аккаунта?' }}
        </span>
        <router-link :to="registerMode ? '/login' : '/register'">
          {{ registerMode ? 'Войти' : 'Зарегистрироваться' }}
        </router-link>
      </div>
    </v-card>
  </div>
</template>

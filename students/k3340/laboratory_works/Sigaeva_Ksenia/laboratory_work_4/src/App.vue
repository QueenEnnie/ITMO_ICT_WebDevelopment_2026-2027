<script setup>
import { computed, provide, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { auth, clearToken, request } from './api'

const route = useRoute()
const router = useRouter()
const drawer = ref(true)
const snackbar = ref(false)
const notice = ref('')
const noticeColor = ref('primary')
const navigation = [
  { title: 'Главная', icon: 'mdi-view-dashboard-outline', to: '/' },
  {
    title: 'Газеты и выпуски',
    icon: 'mdi-newspaper-variant-outline',
    to: '/newspapers',
  },
  { title: 'Типографии и тиражи', icon: 'mdi-printer-outline', to: '/printing-houses' },
  { title: 'Почтовые отделения', icon: 'mdi-postage-stamp', to: '/post-offices' },
  { title: 'Распределение', icon: 'mdi-truck-delivery-outline', to: '/distribution' },
  { title: 'Аналитические запросы', icon: 'mdi-chart-box-outline', to: '/analytics' },
  { title: 'Отчёт', icon: 'mdi-file-chart-outline', to: '/report' },
]
const publicPage = computed(() => ['/login', '/register'].includes(route.path))
const currentTitle = computed(
  () => navigation.find((item) => item.to === route.path)?.title || 'Профиль',
)

function notify(message, color = 'primary') {
  notice.value = message
  noticeColor.value = color
  snackbar.value = true
}
provide('notify', notify)

async function logout() {
  try {
    await request('/api/auth/logout', { method: 'POST' })
  } catch {}
  clearToken()
  router.push('/login')
}
</script>

<template>
  <v-app>
    <template v-if="!publicPage">
      <v-navigation-drawer v-model="drawer" color="#18372f" theme="dark" width="264">
        <div class="brand-panel">
          <div class="brand-mark">Т</div>
          <div>
            <div class="brand-name">Тираж</div>
            <div class="brand-subtitle">газеты · типографии · почта</div>
          </div>
        </div>
        <div class="nav-caption">РАБОЧЕЕ ПРОСТРАНСТВО</div>
        <v-list nav density="comfortable" class="px-3">
          <v-list-item
            v-for="item in navigation"
            :key="item.to"
            :to="item.to"
            :prepend-icon="item.icon"
            :title="item.title"
            rounded="lg"
            class="mb-1"
          />
        </v-list>
        <template #append>
          <div class="drawer-footer">
            <span class="status-dot" />
            Сервер ЛР3 · PostgreSQL
          </div>
        </template>
      </v-navigation-drawer>
      <v-app-bar flat color="transparent" class="top-bar">
        <v-app-bar-nav-icon @click="drawer = !drawer" />
        <v-toolbar-title class="toolbar-title">{{ currentTitle }}</v-toolbar-title>
        <v-spacer />
        <v-chip size="small" variant="tonal" color="primary" class="mr-3">
          {{ auth.user?.role === 'operator' ? 'Оператор' : 'Читатель' }}
        </v-chip>
        <v-btn variant="text" prepend-icon="mdi-account-circle-outline" to="/profile">
          {{ auth.user?.name || 'Профиль' }}
        </v-btn>
        <v-btn icon="mdi-logout" aria-label="Выйти" @click="logout" />
      </v-app-bar>
    </template>
    <v-main>
      <div :class="publicPage ? 'auth-shell' : 'page-shell'">
        <router-view />
      </div>
    </v-main>
    <v-snackbar
      v-model="snackbar"
      :color="noticeColor"
      location="bottom right"
      :timeout="4500"
    >
      {{ notice }}
      <template #actions>
        <v-btn variant="text" @click="snackbar = false">Закрыть</v-btn>
      </template>
    </v-snackbar>
  </v-app>
</template>

<script setup>
import { computed, provide, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { auth, clearToken, request } from './api'

const route = useRoute()
const router = useRouter()
const drawer = ref(window.innerWidth >= 900)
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
  { title: 'Почтовые отделения', icon: 'mdi-mailbox-outline', to: '/post-offices' },
  { title: 'Распределение', icon: 'mdi-truck-delivery-outline', to: '/distribution' },
  { title: 'Справки', icon: 'mdi-chart-box-outline', to: '/analytics' },
  { title: 'Отчёт', icon: 'mdi-file-chart-outline', to: '/report' },
]
const publicPage = computed(() => ['/login', '/register'].includes(route.path))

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
      <v-navigation-drawer v-model="drawer" color="#14233a" theme="dark" width="240">
        <div class="brand-panel">
          <div class="brand-name">Система распределения</div>
        </div>
        <v-list nav density="comfortable" class="px-3">
          <v-list-item
            v-for="item in navigation"
            :key="item.to"
            :to="item.to"
            :prepend-icon="item.icon"
            :title="item.title"
            rounded="sm"
            class="mb-1"
          />
        </v-list>
      </v-navigation-drawer>
      <v-app-bar flat color="surface" class="top-bar" height="56">
        <v-app-bar-nav-icon class="menu-toggle" @click="drawer = !drawer" />
        <v-spacer />
        <v-chip size="small" class="role-chip mr-3">
          {{ auth.user?.role === 'operator' ? 'Оператор' : 'Читатель' }}
        </v-chip>
        <v-btn variant="text" prepend-icon="mdi-account-circle-outline" to="/profile">
          {{ auth.user?.name || 'Профиль' }}
        </v-btn>
        <v-btn icon="mdi-logout" aria-label="Выйти" title="Выйти" @click="logout" />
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

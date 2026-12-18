import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { aliases, mdi } from 'vuetify/iconsets/mdi'
import 'vuetify/styles'
import '@mdi/font/css/materialdesignicons.css'
import './style.css'
import App from './App.vue'
import { auth, loadUser } from './api'
import AuthView from './views/AuthView.vue'
import HomeView from './views/HomeView.vue'
import ProfileView from './views/ProfileView.vue'
import NewspapersView from './views/NewspapersView.vue'
import HousesView from './views/HousesView.vue'
import OfficesView from './views/OfficesView.vue'
import DistributionView from './views/DistributionView.vue'
import AnalyticsView from './views/AnalyticsView.vue'
import ReportView from './views/ReportView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', component: AuthView, meta: { public: true } },
    { path: '/register', component: AuthView, meta: { public: true } },
    { path: '/', component: HomeView },
    { path: '/profile', component: ProfileView },
    { path: '/newspapers', component: NewspapersView },
    { path: '/printing-houses', component: HousesView },
    { path: '/post-offices', component: OfficesView },
    { path: '/distribution', component: DistributionView },
    { path: '/analytics', component: AnalyticsView },
    { path: '/report', component: ReportView },
  ],
})

router.beforeEach(async (to) => {
  if (auth.token && !auth.user) {
    try {
      await loadUser()
    } catch {
      return '/login'
    }
  }
  if (!to.meta.public && !auth.token) return '/login'
  if (to.meta.public && auth.token) return '/'
})

const vuetify = createVuetify({
  components,
  directives,
  theme: {
    defaultTheme: 'newspaper',
    themes: {
      newspaper: {
        dark: false,
        colors: {
          primary: '#1F3A5F',
          secondary: '#5B6778',
          background: '#F4F6F9',
          surface: '#ffffff',
          error: '#B3261E',
        },
      },
    },
  },
  icons: { defaultSet: 'mdi', aliases, sets: { mdi } },
})

createApp(App).use(router).use(vuetify).mount('#app')

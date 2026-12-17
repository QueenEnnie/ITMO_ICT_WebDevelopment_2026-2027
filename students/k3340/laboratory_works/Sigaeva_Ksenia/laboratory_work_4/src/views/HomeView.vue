<script setup>
import { auth } from '../api'

const sections = [
  {
    title: 'Газеты и выпуски',
    icon: 'mdi-newspaper-variant-outline',
    description: 'Каталог изданий, даты выпусков, индексы и цены.',
    to: '/newspapers',
  },
  {
    title: 'Типографии и тиражи',
    icon: 'mdi-printer-outline',
    description: 'Производственные площадки и напечатанные партии.',
    to: '/printing-houses',
  },
  {
    title: 'Почтовые отделения',
    icon: 'mdi-postage-stamp',
    description: 'Адреса отделений и потребности в экземплярах.',
    to: '/post-offices',
  },
  {
    title: 'Распределение',
    icon: 'mdi-truck-delivery-outline',
    description: 'Назначение тиражей и контроль отправки.',
    to: '/distribution',
  },
  {
    title: 'Аналитические запросы',
    icon: 'mdi-chart-box-outline',
    description: 'Пять запросов по варианту 6.',
    to: '/analytics',
  },
  {
    title: 'Отчёт',
    icon: 'mdi-file-chart-outline',
    description: 'Итоги работы типографий с почтовыми отделениями.',
    to: '/report',
  },
]
</script>

<template>
  <div class="hero mb-8">
    <div class="eyebrow" style="color: #b7d6bf">РАСПРЕДЕЛЕНИЕ ПЕЧАТНЫХ ИЗДАНИЙ</div>
    <h1>Вся работа с газетами — в одной системе.</h1>
    <p>
      Планируйте выпуски, отслеживайте тиражи и проверяйте, какие экземпляры направлены
      в почтовые отделения.
    </p>
    <v-btn
      color="white"
      variant="flat"
      to="/distribution"
      append-icon="mdi-arrow-right"
    >
      Открыть распределение
    </v-btn>
  </div>
  <div class="d-flex justify-space-between align-center mb-4">
    <div>
      <div class="eyebrow">НАВИГАЦИЯ</div>
      <h2 class="section-title">Рабочие разделы</h2>
    </div>
    <v-chip variant="tonal" color="primary">
      {{
        auth.user?.role === 'operator' ? 'Доступно изменение данных' : 'Режим просмотра'
      }}
    </v-chip>
  </div>
  <v-row>
    <v-col v-for="section in sections" :key="section.to" cols="12" sm="6" lg="4">
      <v-card class="surface-card metric-card pa-5 h-100" :to="section.to" hover>
        <div class="metric-icon mb-5"><v-icon :icon="section.icon" size="23" /></div>
        <div class="section-title mb-2" style="font-size: 17px">
          {{ section.title }}
        </div>
        <p class="muted mb-0">{{ section.description }}</p>
        <v-icon
          icon="mdi-arrow-top-right"
          class="position-absolute"
          style="right: 22px; top: 24px; color: #8ba99a"
        />
      </v-card>
    </v-col>
  </v-row>
</template>

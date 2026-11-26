<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { errorMessage, type Access, type Request } from './api'
import { catalogs } from './catalogs'
import CatalogPanel from './CatalogPanel.vue'
import TrafficPanel from './TrafficPanel.vue'
import ChargingPanel from './ChargingPanel.vue'
import ReportPanel from './ReportPanel.vue'

const props = defineProps<{ access: Access; request: Request }>()
defineEmits<{ disconnect: [] }>()

const lots = ref(props.access.lots)
const lotId = ref(lots.value[0]?.id ?? '')
const lot = computed(() => lots.value.find(item => item.id === lotId.value))
const groups = [
  { label: '车场', items: ['lots', 'sessions', 'gate-events', 'reports'] },
  { label: '物业档案', items: ['buildings', 'units', 'occupants', 'vehicles', 'spaces', 'space-bindings'] },
  { label: '停车配置', items: ['lanes', 'tariff-versions', 'monthly-passes', 'charging'] },
]
const labels: Record<string, string> = {
  sessions: '在场车辆', 'gate-events': '道闸记录', reports: '汇总报表', charging: '充电减免',
}
const pages = groups.flatMap(group => group.items)
const page = ref('sessions')
const catalog = computed(() => catalogs[page.value])
const title = computed(() => catalog.value?.label ?? labels[page.value])

function readPage() {
  const next = window.location.hash.slice(1)
  page.value = pages.includes(next) ? next : lot.value ? 'sessions' : 'lots'
}
readPage()
onMounted(() => window.addEventListener('hashchange', readPage))
onUnmounted(() => window.removeEventListener('hashchange', readPage))

async function refreshLots() {
  try {
    lots.value = (await props.request<Access>('/access/me')).lots
    if (!lot.value) lotId.value = lots.value[0]?.id ?? ''
  } catch (error) {
    window.alert(errorMessage(error))
  }
}
</script>

<template>
  <div class="console">
    <aside class="sidebar">
      <a class="console-brand" href="#sessions"><span class="brand-mark" aria-hidden="true">P</span><span>自由泊<small>车场管理</small></span></a>
      <nav aria-label="管理后台">
        <div v-for="group in groups" :key="group.label" class="nav-group">
          <p>{{ group.label }}</p>
          <a v-for="item in group.items" :key="item" :href="'#' + item" :aria-current="page === item ? 'page' : undefined">
            {{ catalogs[item]?.label ?? labels[item] }}
          </a>
        </div>
      </nav>
    </aside>
    <div class="console-body">
      <header class="topbar">
        <label class="lot-select">当前车场
          <select v-model="lotId" :disabled="!lots.length">
            <option v-if="!lots.length" value="">暂无车场</option>
            <option v-for="item in lots" :key="item.id" :value="item.id">{{ item.name }} · {{ item.code }}</option>
          </select>
        </label>
        <button type="button" class="quiet" @click="$emit('disconnect')">退出连接</button>
      </header>
      <main class="workspace">
        <h1>{{ title }}</h1>
        <CatalogPanel v-if="page === 'lots'" key="lots" :name="page" :request="request" :lots="lots" :can-edit="access.role === 'admin'" @lots-changed="refreshLots" />
        <div v-else-if="!lot" class="panel empty-state">
          <strong>暂无可用车场</strong>
          <a href="#lots">查看车场档案</a>
        </div>
        <template v-else>
          <CatalogPanel v-if="catalog" :key="lot.id + page" :name="page" :request="request" :lot="lot" can-edit />
          <TrafficPanel v-else-if="page === 'sessions' || page === 'gate-events'" :key="lot.id + page" :mode="page" :lot="lot" :request="request" />
          <ChargingPanel v-else-if="page === 'charging'" :key="lot.id" :lot="lot" :request="request" :enabled="access.chargingEnabled" />
          <ReportPanel v-else :key="lot.id" :lot="lot" :lots="lots" :request="request" />
        </template>
      </main>
    </div>
  </div>
</template>

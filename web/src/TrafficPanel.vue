<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { dateTime, errorMessage, type Lot, type Request } from './api'

const props = defineProps<{ mode: 'sessions' | 'gate-events'; lot: Lot; request: Request }>()
interface ActiveSession { id: string; plate: string; enteredAt: string; entryLaneId: string; spaceId?: string; monthlyPassValid?: boolean }
interface GateEvent { sessionId: string; eventId?: string; laneCode: string; plate: string; direction: string; occurredAt: string }
interface Lookup { id: string; code: string }
interface Page<T> { items: T[]; hasMore: boolean }

const sessions = ref<ActiveSession[]>([])
const events = ref<GateEvent[]>([])
const lanes = ref<Lookup[]>([])
const spaces = ref<Lookup[]>([])
const busy = ref(false)
const plate = ref('')
const filter = ref('')
const page = ref(1)
const hasMore = ref(false)
const ready = ref(false)
const controller = new AbortController()

async function load(nextPage = 1, nextPlate = plate.value.trim()) {
  busy.value = true
  const base = '/lots/' + props.lot.id
  const query = '?' + new URLSearchParams({ plate: nextPlate, page: String(nextPage) })
  const get = <T>(path: string) => props.request<T>(base + path, 'GET', undefined, controller.signal)
  try {
    if (props.mode === 'sessions') {
      const [result, currentLanes, currentSpaces] = await Promise.all([
        get<Page<ActiveSession>>('/sessions' + query), get<Lookup[]>('/lanes'), get<Lookup[]>('/spaces'),
      ])
      sessions.value = result.items
      lanes.value = currentLanes
      spaces.value = currentSpaces
      hasMore.value = result.hasMore
    } else {
      const result = await get<Page<GateEvent>>('/gate/events' + query)
      events.value = result.items
      hasMore.value = result.hasMore
    }
    page.value = nextPage
    filter.value = nextPlate
    ready.value = true
  } catch (error) {
    if (!controller.signal.aborted) window.alert(errorMessage(error))
  } finally {
    busy.value = false
  }
}

onMounted(() => load())
onUnmounted(() => controller.abort())
</script>

<template>
  <section class="panel">
    <form class="toolbar" @submit.prevent="load()">
      <label>车牌<input v-model="plate" maxlength="32" placeholder="输入完整车牌"></label>
      <div class="actions">
        <button class="primary" :disabled="busy">查询</button>
        <button type="button" :disabled="busy" @click="plate = ''; load(1, '')">重置</button>
      </div>
    </form>
    <p v-if="busy" class="empty-state" role="status">正在读取记录…</p>
    <p v-else-if="!ready || (!sessions.length && !events.length)" class="empty-state">
      {{ !ready ? '读取失败，请重新查询。' : mode === 'sessions' ? '暂无符合条件的在场车辆' : '暂无符合条件的进出记录' }}
    </p>
    <div v-else class="table-scroll">
      <table v-if="mode === 'sessions'">
        <thead><tr><th>车牌</th><th>入场时间</th><th>入场车道</th><th>车位</th><th>入场月卡</th></tr></thead>
        <tbody><tr v-for="session in sessions" :key="session.id">
          <td class="plate">{{ session.plate }}</td>
          <td>{{ dateTime(session.enteredAt, lot.timeZone) }}</td>
          <td>{{ lanes.find(lane => lane.id === session.entryLaneId)?.code ?? session.entryLaneId }}</td>
          <td>{{ spaces.find(space => space.id === session.spaceId)?.code ?? '—' }}</td>
          <td>{{ session.monthlyPassValid === undefined ? '—' : session.monthlyPassValid ? '有效' : '无有效月卡' }}</td>
        </tr></tbody>
      </table>
      <table v-else>
        <thead><tr><th>车牌</th><th>方向</th><th>车道</th><th>发生时间</th><th>入场事件编号</th></tr></thead>
        <tbody><tr v-for="event in events" :key="event.sessionId + event.direction">
          <td class="plate">{{ event.plate }}</td>
          <td><span class="tag" :class="{ 'tag-neutral': event.direction === 'exit' }">{{ event.direction === 'entry' ? '入场' : '出场' }}</span></td>
          <td>{{ event.laneCode }}</td>
          <td>{{ dateTime(event.occurredAt, lot.timeZone) }}</td>
          <td>{{ event.eventId ?? '—' }}</td>
        </tr></tbody>
      </table>
    </div>
    <div v-if="ready && (hasMore || page > 1)" class="pagination">
      <button type="button" :disabled="busy || page === 1" @click="load(page - 1, filter)">上一页</button>
      <span>第 {{ page }} 页</span>
      <button type="button" :disabled="busy || !hasMore" @click="load(page + 1, filter)">下一页</button>
    </div>
  </section>
</template>

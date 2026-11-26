<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { errorMessage, localInput, money, type Lot, type Request } from './api'

const props = defineProps<{ lot: Lot; lots: Lot[]; request: Request }>()
interface Amounts { currency: string; grossMinor: number; discountMinor: number; receivableMinor: number; receivedMinor: number }
interface LotTotals extends Amounts { lotId: string; code: string; entries: number; exits: number }
interface Report { entries: number; exits: number; lots: LotTotals[]; currencies: Amounts[] }

const now = new Date()
const from = ref(localInput(new Date(now.getFullYear(), now.getMonth(), now.getDate())).slice(0, 16))
const until = ref(localInput(new Date(now.getFullYear(), now.getMonth(), now.getDate() + 1)).slice(0, 16))
const scope = ref('current')
const report = ref<Report>()
const invalid = ref('')
const busy = ref(false)
const controller = new AbortController()

async function load() {
  invalid.value = ''
  const start = new Date(from.value)
  const end = new Date(until.value)
  if (!(end > start)) {
    invalid.value = '结束时间必须晚于开始时间。'
    return
  }
  const query = new URLSearchParams({ from: start.toISOString(), until: end.toISOString() })
  if (scope.value === 'current') query.set('lotId', props.lot.id)
  report.value = undefined
  busy.value = true
  try {
    report.value = await props.request<Report>('/reports/summary?' + query, 'GET', undefined, controller.signal)
  } catch (error) {
    if (!controller.signal.aborted) window.alert(errorMessage(error))
  } finally {
    busy.value = false
  }
}
onMounted(load)
onUnmounted(() => controller.abort())
</script>

<template>
  <section class="panel">
    <form class="toolbar" @submit.prevent="load" @input="report = undefined" @change="report = undefined">
      <label>开始时间<input v-model="from" type="datetime-local" required :disabled="busy"></label>
      <label>结束时间<input v-model="until" type="datetime-local" required :disabled="busy"></label>
      <label>统计范围<select v-model="scope" :disabled="busy"><option value="current">当前车场</option><option value="all">全部授权车场</option></select></label>
      <button class="primary" :disabled="busy">查询</button>
    </form>
    <p class="muted">按当前设备时区选择统计区间，含开始时间，截止到结束时间前。</p>
    <p v-if="invalid" class="field-error" role="alert">{{ invalid }}</p>
    <p v-if="busy" class="empty-state" role="status">正在汇总…</p>
    <template v-if="report">
      <div class="stats">
        <div><span>入场</span><strong>{{ report.entries }}</strong></div>
        <div><span>出场</span><strong>{{ report.exits }}</strong></div>
        <div v-for="item in report.currencies" :key="item.currency"><span>{{ item.currency }} 实收</span><strong>{{ money(item.receivedMinor, item.currency) }}</strong></div>
      </div>
      <div class="table-scroll">
        <table>
          <thead><tr><th>车场</th><th>入场</th><th>出场</th><th>优惠前</th><th>减免</th><th>应收</th><th>实收</th></tr></thead>
          <tbody><tr v-for="row in report.lots" :key="row.lotId">
            <td>{{ lots.find(item => item.id === row.lotId)?.name ?? row.code }} · {{ row.currency }}</td>
            <td>{{ row.entries }}</td><td>{{ row.exits }}</td><td>{{ money(row.grossMinor, row.currency) }}</td>
            <td>{{ money(row.discountMinor, row.currency) }}</td><td>{{ money(row.receivableMinor, row.currency) }}</td><td>{{ money(row.receivedMinor, row.currency) }}</td>
          </tr></tbody>
        </table>
      </div>
    </template>
  </section>
</template>

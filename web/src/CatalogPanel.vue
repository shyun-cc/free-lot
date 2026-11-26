<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { dateTime, errorMessage, localInput, type Lot, type Request } from './api'
import { catalogs, type Field, type RecordData, type Value } from './catalogs'

const props = defineProps<{ name: string; request: Request; lot?: Lot; lots?: Lot[]; canEdit: boolean }>()
const emit = defineEmits<{ lotsChanged: [] }>()
const catalog = catalogs[props.name]
const prefix = props.lot ? '/lots/' + props.lot.id : ''
const path = prefix + '/' + props.name
const rows = ref<RecordData[]>([])
const related = ref<Record<string, RecordData[]>>({})
const displayed = computed<RecordData[]>(() => props.lots?.map(lot => ({ ...lot })) ?? rows.value)
const loading = ref(false)
const loaded = ref(Boolean(props.lots))
const dialog = ref<HTMLDialogElement>()
const editing = ref<RecordData>()
const form = ref<Record<string, Value>>({})
const formError = ref('')
const busy = ref(false)
const dirty = ref(false)
const controller = new AbortController()
const dependencyNames = new Set<string>()

function addDependencies(fields: Field[]) {
  for (const field of fields) {
    if (field.related && !dependencyNames.has(field.related)) {
      dependencyNames.add(field.related)
      addDependencies(catalogs[field.related].fields)
    }
  }
}
addDependencies(catalog.fields)

async function load() {
  if (props.lots) return
  loading.value = true
  try {
    const [current, ...lookups] = await Promise.all([props.name, ...dependencyNames].map(name =>
      props.request<RecordData[]>(prefix + '/' + name, 'GET', undefined, controller.signal),
    ))
    rows.value = current
    related.value = Object.fromEntries([...dependencyNames].map((name, index) => [name, lookups[index]]))
    loaded.value = true
  } catch (error) {
    if (!controller.signal.aborted) window.alert(errorMessage(error))
  } finally {
    loading.value = false
  }
}
onMounted(load)
onUnmounted(() => controller.abort())

function recordLabel(name: string, row: RecordData): string {
  const fields = catalogs[name].fields
  const parent = fields.find(field => field.related)
  const own = [row.code, row.name, row.plate].filter(Boolean).join(' · ')
  if (parent?.related) {
    const match = related.value[parent.related]?.find(record => record.id === row[parent.key])
    if (match) return recordLabel(parent.related, match) + ' / ' + own
  }
  return own || row.id
}

function display(field: Field, row: RecordData) {
  const value = row[field.key]
  if (field.type === 'datetime-local') return dateTime(String(value), props.lot?.timeZone ?? 'UTC')
  if (field.options) return field.options[String(value)] ?? value
  if (field.related) {
    const match = related.value[field.related]?.find(record => record.id === value)
    if (match) return recordLabel(field.related, match)
  }
  return value
}

const missingReference = computed(() => catalog.fields.some(field => field.related && !related.value[field.related]?.length))

function open(row?: RecordData) {
  editing.value = row
  form.value = Object.fromEntries(catalog.fields.map(field => {
    const value = row?.[field.key]
    return [field.key, field.type === 'datetime-local' && typeof value === 'string'
      ? localInput(new Date(value))
      : value ?? field.default ?? '']
  }))
  formError.value = ''
  dirty.value = false
  dialog.value?.showModal()
}
function close() {
  if (!busy.value && (!dirty.value || window.confirm('放弃未保存的修改？'))) dialog.value?.close()
}

async function save() {
  const body: Record<string, Value> = {}
  formError.value = ''
  for (const field of catalog.fields) {
    const raw = form.value[field.key]
    const value = typeof raw === 'string' ? raw.trim() : raw
    if (value === '') {
      formError.value = '请填写' + field.label + '。'
      return
    }
    if (field.type === 'datetime-local') {
      const original = editing.value?.[field.key]
      const date = new Date(String(value))
      if (Number.isNaN(date.getTime())) {
        formError.value = '请输入有效的' + field.label + '。'
        return
      }
      body[field.key] = typeof original === 'string' && localInput(new Date(original)) === localInput(date)
        ? original : date.toISOString()
    } else {
      body[field.key] = field.type === 'number' ? Number(value) : value
    }
  }
  if (body.validFrom && body.validUntil && Date.parse(String(body.validFrom)) >= Date.parse(String(body.validUntil))) {
    formError.value = '失效时间必须晚于生效时间。'
    return
  }
  busy.value = true
  try {
    const row = editing.value
    await props.request(path + (row ? '/' + row.id : ''), row ? 'PUT' : 'POST', body)
    dialog.value?.close()
    if (props.lots) emit('lotsChanged')
    else await load()
  } catch (error) {
    if (!controller.signal.aborted) window.alert(errorMessage(error))
  } finally {
    busy.value = false
  }
}

async function remove(row: RecordData) {
  if (!window.confirm('确定删除这条' + catalog.entity + '记录？')) return
  busy.value = true
  try {
    await props.request(path + '/' + row.id, 'DELETE')
    if (props.lots) emit('lotsChanged')
    else await load()
  } catch (error) {
    if (!controller.signal.aborted) window.alert(errorMessage(error))
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <section class="panel">
    <div class="toolbar">
      <p>{{ catalog.description }}</p>
      <div class="actions">
        <button v-if="!lots" type="button" :disabled="loading || busy" @click="load">刷新</button>
        <button v-if="canEdit" type="button" class="primary" :disabled="loading || busy || !loaded || missingReference" @click="open()">
          {{ catalog.appendOnly ? '发布费率版本' : '新增' + catalog.entity }}
        </button>
      </div>
    </div>
    <p v-if="loaded && missingReference" class="muted">新增前请先维护所需的关联档案。</p>
    <p v-if="loading" class="empty-state" role="status">正在读取档案…</p>
    <p v-else-if="!loaded || !displayed.length" class="empty-state">{{ loaded ? '暂无记录' : '读取失败，请刷新重试。' }}</p>
    <div v-else class="table-scroll">
      <table>
        <thead><tr><th v-for="field in catalog.fields" :key="field.key" scope="col">{{ field.label }}</th><th v-if="canEdit && !catalog.appendOnly" scope="col">操作</th></tr></thead>
        <tbody>
          <tr v-for="row in displayed" :key="row.id">
            <td v-for="field in catalog.fields" :key="field.key">{{ display(field, row) }}</td>
            <td v-if="canEdit && !catalog.appendOnly" class="actions">
              <button type="button" class="text-button" :disabled="busy" @click="open(row)">编辑</button>
              <button type="button" class="text-button danger" :disabled="busy" @click="remove(row)">删除</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <dialog ref="dialog" aria-labelledby="editor-title" @cancel.prevent="close">
      <h2 id="editor-title">{{ editing ? '编辑' : '新增' }}{{ catalog.entity }}</h2>
      <p v-if="catalog.fields.some(field => field.type === 'datetime-local')" class="muted">时间按当前设备时区录入，保存后按车场时区显示。</p>
      <form class="stack" @submit.prevent="save" @input="dirty = true" @change="dirty = true">
        <label v-for="field in catalog.fields" :key="field.key">
          {{ field.label }}
          <select v-if="field.options || field.related" v-model="form[field.key]" required :disabled="busy">
            <option value="" disabled>请选择</option>
            <option v-for="(label, value) in field.options" :key="value" :value="value">{{ label }}</option>
            <option v-for="option in (field.related ? related[field.related] : [])" :key="option.id" :value="option.id">
              {{ recordLabel(field.related!, option) }}
            </option>
          </select>
          <input v-else v-model="form[field.key]" :type="field.type ?? 'text'" :maxlength="field.max" :min="field.min"
            :max="field.type === 'number' ? 2147483647 : undefined" :step="field.type === 'datetime-local' ? '0.001' : undefined"
            required :disabled="busy || (field.locked && !!editing)">
        </label>
        <p v-if="formError" class="field-error" role="alert">{{ formError }}</p>
        <div class="actions right">
          <button type="button" :disabled="busy" @click="close">取消</button>
          <button class="primary" :disabled="busy">{{ busy ? '保存中…' : '保存' }}</button>
        </div>
      </form>
    </dialog>
  </section>
</template>

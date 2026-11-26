export type Value = string | number | boolean
export type RecordData = { id: string } & Record<string, Value>
export interface Field {
  key: string
  label: string
  type?: 'number' | 'datetime-local'
  min?: number
  max?: number
  options?: Record<string, string>
  related?: string
  default?: Value
  locked?: boolean
}
export interface Catalog {
  label: string
  entity: string
  description: string
  fields: Field[]
  appendOnly?: boolean
}

const code: Field = { key: 'code', label: '编号', max: 64 }
const name: Field = { key: 'name', label: '名称', max: 120 }
const plate: Field = { key: 'plate', label: '车牌', max: 32 }
const period: Field[] = [
  { key: 'validFrom', label: '生效时间', type: 'datetime-local' },
  { key: 'validUntil', label: '失效时间', type: 'datetime-local' },
]

export const catalogs: Record<string, Catalog> = {
  lots: {
    label: '车场档案', entity: '车场', description: '配置车场名称、编号、时区和结算币种。',
    fields: [
      { ...code, max: 32 }, name,
      { key: 'timeZone', label: 'IANA 时区', default: 'Asia/Shanghai' },
      { key: 'currency', label: '币种代码', default: 'CNY', max: 3, locked: true },
    ],
  },
  buildings: { label: '楼栋', entity: '楼栋', description: '登记车场所属物业的楼栋。', fields: [code, name] },
  units: {
    label: '房屋', entity: '房屋', description: '在楼栋下维护房号。',
    fields: [{ key: 'buildingId', label: '楼栋', related: 'buildings' }, { ...code, label: '房号' }],
  },
  occupants: {
    label: '住户与商户', entity: '人员', description: '登记房屋对应的住户或商户。',
    fields: [
      { key: 'unitId', label: '房屋', related: 'units' },
      { key: 'kind', label: '类型', options: { resident: '住户', merchant: '商户' } }, name,
    ],
  },
  vehicles: {
    label: '车辆', entity: '车辆', description: '维护住户和商户名下的车牌。',
    fields: [{ key: 'occupantId', label: '人员', related: 'occupants' }, plate],
  },
  spaces: { label: '车位', entity: '车位', description: '维护当前车场的车位编号。', fields: [code] },
  'space-bindings': {
    label: '车位绑定', entity: '绑定', description: '为车辆配置带有效期的车位绑定。',
    fields: [
      { key: 'vehicleId', label: '车辆', related: 'vehicles' },
      { key: 'spaceId', label: '车位', related: 'spaces' }, ...period,
    ],
  },
  lanes: {
    label: '车道', entity: '车道', description: '维护入场、出场和双向车道。',
    fields: [code, { key: 'direction', label: '通行方向', options: { entry: '入场', exit: '出场', bidirectional: '双向' } }],
  },
  'tariff-versions': {
    label: '费率版本', entity: '费率', description: '发布新的生效版本。车辆入场时锁定当时生效的费率。',
    appendOnly: true,
    fields: [
      { key: 'effectiveFrom', label: '生效时间', type: 'datetime-local' },
      { key: 'freeMinutes', label: '免费分钟', type: 'number', min: 0, default: 0 },
      { key: 'stepMinutes', label: '计费步长（分钟）', type: 'number', min: 1, default: 30 },
      { key: 'stepPriceMinor', label: '每步金额（最小货币单位）', type: 'number', min: 0 },
    ],
  },
  'monthly-passes': {
    label: '月卡', entity: '月卡', description: '为指定车牌设置月卡有效期。',
    fields: [plate, ...period],
  },
}

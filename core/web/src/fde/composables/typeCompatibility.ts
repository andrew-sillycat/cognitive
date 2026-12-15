import type { DesignProperty, SharedProperty } from '../api/ontologyDesign.api'

export const builtinFunctionScalarTypes: Array<{ value: string; label: string }> = [
  { value: 'money_fen', label: 'money_fen · 金额整数分(int64)' },
  { value: 'rate_bps', label: 'rate_bps · 万分比基点(bps)' },
  { value: 'credit_code', label: 'credit_code · 18位统一社会信用代码' },
  { value: 'id_card', label: 'id_card · 18位身份证号' },
  { value: 'phone', label: 'phone · 手机号/E.164' },
  { value: 'email', label: 'email · 电子邮箱' },
  { value: 'integer', label: 'integer · 整数' },
  { value: 'long', label: 'long · 64位长整数' },
  { value: 'double', label: 'double · 浮点数' },
  { value: 'decimal', label: 'decimal · 定点高精度十进制' },
  { value: 'string', label: 'string · 字符串' },
  { value: 'boolean', label: 'boolean · 布尔值' },
  { value: 'date', label: 'date · 日期(YYYY-MM-DD)' },
  { value: 'timestamp', label: 'timestamp · 时间戳(RFC3339)' },
]

function canonicalType(t = ''): string {
  switch (t) {
    case 'integer': return 'int'
    case 'long': return 'int64'
    case 'boolean': return 'bool'
    case 'double':
    case 'number': return 'float'
    case 'text': return 'string'
    case 'datetime': return 'timestamp'
    default: return t
  }
}

export function compatibleInterfaceProperty(shared: SharedProperty, prop: DesignProperty): boolean {
  const isStruct = (t = '') => t === 'struct' || t === 'struct[]'
  if (isStruct(shared.type) || isStruct(prop.type)) {
    return shared.type === prop.type && (shared.struct_ref || '') === (prop.struct_ref || '')
  }
  if (shared.struct_ref || prop.struct_ref) return false
  return canonicalType(shared.type) === canonicalType(prop.type)
}

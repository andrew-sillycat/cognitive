import type { ValueType } from '../api/groups.api'
import type { DesignProperty, SharedProperty } from '../api/ontologyDesign.api'

export const scalarValueTypes = new Set([
  'string', 'text', 'enum',
  'integer', 'int', 'int64', 'long',
  'float', 'double', 'number',
  'decimal', 'money_fen', 'rate_bps',
  'boolean', 'bool',
  'date', 'datetime', 'timestamp',
])

export function supportsValueTypeBinding(propertyType = ''): boolean {
  return scalarValueTypes.has(propertyType)
}

export function compatibleValueBaseType(baseType = '', propertyType = ''): boolean {
  switch (baseType) {
    case 'string':
      return propertyType === 'string' || propertyType === 'text' || propertyType === 'enum'
    case 'integer':
    case 'long':
      return propertyType === 'int' || propertyType === 'integer' || propertyType === 'int64' || propertyType === 'long'
    case 'double':
      return propertyType === 'float' || propertyType === 'double' || propertyType === 'number' || propertyType === 'decimal'
    case 'decimal':
      return propertyType === 'decimal' || propertyType === 'money_fen' || propertyType === 'rate_bps' ||
        propertyType === 'float' || propertyType === 'double' || propertyType === 'number'
    case 'boolean':
      return propertyType === 'bool' || propertyType === 'boolean'
    case 'date':
      return propertyType === 'date'
    case 'timestamp':
      return propertyType === 'timestamp' || propertyType === 'datetime'
    default:
      return false
  }
}

export function defaultPropertyTypeForBaseType(baseType = ''): string {
  switch (baseType) {
    case 'integer': return 'int'
    case 'long': return 'int64'
    case 'double': return 'float'
    case 'decimal': return 'decimal'
    case 'boolean': return 'bool'
    case 'date': return 'date'
    case 'timestamp': return 'timestamp'
    default: return 'string'
  }
}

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

export function formatValueTypeConstraints(vt?: ValueType): string {
  if (!vt) return ''
  const c = vt.constraints || {}
  const parts: string[] = [`基础类型 ${vt.base_type}`]
  if (typeof c.regex === 'string' && c.regex) parts.push(`正则 ${c.regex}`)
  if (typeof c.min_length === 'number' || typeof c.max_length === 'number') {
    parts.push(`长度 ${c.min_length ?? 0} ~ ${c.max_length ?? '∞'}`)
  }
  if (typeof c.min === 'number' || typeof c.max === 'number') {
    parts.push(`范围 ${c.min ?? '-∞'} ~ ${c.max ?? '∞'}`)
  }
  if (Array.isArray(c.enum) && c.enum.length) {
    parts.push(`枚举 ${c.enum.slice(0, 5).join(' / ')}${c.enum.length > 5 ? '…' : ''}`)
  }
  return parts.join(' · ')
}

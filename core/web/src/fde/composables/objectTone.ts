export type OntologyResourceKind =
  | 'object'
  | 'cube'
  | 'relation'
  | 'struct'
  | 'property'
  | 'shared'
  | 'interface'
  | 'terminology'
  | 'logic'
  | 'action'
  | 'function'
  | 'journey'
  | 'blueprint'
  | 'group'

export const objectPalette = {
  org: '#2563eb',
  person: '#db2777',
  money: '#c56a00',
  asset: '#0d9488',
  doc: '#7c3aed',
} as const

const paletteValues = Object.values(objectPalette)

export const knownObjectKinds: Record<string, keyof typeof objectPalette> = {
  Organization: 'org',
  NaturalPerson: 'person',
  CreditFacility: 'money',
  CollateralAsset: 'asset',
  BusinessContract: 'doc',
}

const resourceTones: Record<Exclude<OntologyResourceKind, 'object'>, string> = {
  cube: '#2563eb',
  relation: '#2563eb',
  struct: '#0d9488',
  property: '#475569',
  shared: '#0284c7',
  interface: '#7c3aed',
  terminology: '#c56a00',
  logic: '#2563eb',
  action: '#d97706',
  function: '#7c3aed',
  journey: '#059669',
  blueprint: '#1d4ed8',
  group: '#4f46e5',
}

export const ontologyIconPaths: Record<string, string> = {
  org: 'M2 21h20M4 21V4h11v17M15 9h5v12M8 8h3M8 12h3M8 16h3',
  person: 'M16 7a4 4 0 1 1-8 0 4 4 0 1 1 8 0M4 21v-2a8 6 0 0 1 16 0v2Z',
  asset: 'M3 21V6l6 4V6l6 4V3h5l1 18ZM7 15h1m3 0h1m3 0h1',
  money: 'M2 5h20v14H2ZM15 12a3 3 0 1 1-6 0 3 3 0 1 1 6 0M5 12h.2M19 12h-.2',
  doc: 'M5 2h10l4 4v16H5ZM14 2v6h5M9 12h6M9 16h5',
  all: 'M12 3l10 5-10 5L2 8zM2 12l10 5 10-5M2 16l10 5 10-5',
  cube: 'M12 2 3 7v10l9 5 9-5V7L12 2Zm0 20V12M3 7l9 5 9-5',
  relation: 'M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7l-1.7 1.7M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7l1.7-1.7',
  struct: 'M9 3H8a3 3 0 0 0-3 3v3a3 3 0 0 1-3 3 3 3 0 0 1 3 3v3a3 3 0 0 0 3 3h1M15 3h1a3 3 0 0 1 3 3v3a3 3 0 0 0 3 3 3 3 0 0 0-3 3v3a3 3 0 0 1-3 3h-1',
  property: 'M4 4h16v16H4zM4 9h16M10 9v11M4 14h16',
  shared: 'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0ZM2 12h20M12 2a16 16 0 0 0 0 20 16 16 0 0 0 0-20Z',
  interface: 'M9 3h6v6H9zM12 9v4M5 16v-3h14v3M8 19a3 3 0 1 1-6 0 3 3 0 1 1 6 0Zm14 0a3 3 0 1 1-6 0 3 3 0 1 1 6 0Z',
  terminology: 'M3 3h9l10 10-9 9L3 12ZM8 7a1 1 0 1 0 0 2 1 1 0 0 0 0-2Z',
  logic: 'M12 3v3M8 2h8v4H8zM5 16v-5h14v5M12 6v5M2 16h6v5H2zM16 16h6v5h-6z',
  action: 'M14 2 4 14h7l-1 8 10-12h-7Z',
  function: 'M14 4c-3-2-5 0-5.5 3L6 18c-.5 3-2 4-4 3M4 11h8M14 12l7 8M21 12l-7 8',
  journey: 'M6 7a2.5 2.5 0 1 1 0-5 2.5 2.5 0 1 1 0 5ZM18 22a2.5 2.5 0 1 1 0-5 2.5 2.5 0 1 1 0 5ZM8.5 4.5H16a3.75 3.75 0 0 1 0 7.5H8a3.75 3.75 0 0 0 0 7.5h7.5',
  blueprint: 'M3 4h18v16H3zM3 9h18M3 15h18M9 4v16M15 4v16',
  group: 'M3 6h6l2 2h10v12H3zM3 12h18',
}

export function objectTone(kind = '', resource: OntologyResourceKind = 'object'): string {
  if (resource !== 'object') {
    if (resource === 'struct' && /money|amount|price/i.test(kind)) return objectPalette.money
    return resourceTones[resource]
  }
  const direct = knownObjectKinds[kind]
  if (direct) return objectPalette[direct]
  const sum = Array.from(kind).reduce((n, c) => n + c.charCodeAt(0), 0)
  return paletteValues[sum % paletteValues.length] ?? objectPalette.org
}

export function objectIconName(kind = '', resource: OntologyResourceKind = 'object'): string {
  if (resource !== 'object') {
    if (resource === 'struct' && /money|amount|price/i.test(kind)) return 'money'
    return resource
  }
  const direct = knownObjectKinds[kind]
  if (direct) return direct
  const lower = kind.toLowerCase()
  if (lower.includes('person') || lower.includes('user') || lower.includes('employee')) return 'person'
  if (lower.includes('org') || lower.includes('company') || lower.includes('enterprise')) return 'org'
  if (lower.includes('credit') || lower.includes('loan') || lower.includes('money') || lower.includes('payment')) return 'money'
  if (lower.includes('asset') || lower.includes('equipment') || lower.includes('machine') || lower.includes('collateral')) return 'asset'
  if (lower.includes('contract') || lower.includes('lease') || lower.includes('doc') || lower.includes('report')) return 'doc'
  return 'all'
}

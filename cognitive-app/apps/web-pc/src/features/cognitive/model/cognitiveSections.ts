import { t } from '@dintal/i18n'

export const CognitiveSectionEnum = {
  Home: 'home',
  BusinessMap: 'business-map',
  Scenarios: 'scenarios',
  Metamodel: 'metamodel',
  Lineage: 'lineage'
} as const

export type CognitiveSection = (typeof CognitiveSectionEnum)[keyof typeof CognitiveSectionEnum]

export interface CognitiveSectionItem {
  key: CognitiveSection
  routeName: string
  label: () => string
}

export const cognitiveSections: CognitiveSectionItem[] = [
  { key: CognitiveSectionEnum.Home, routeName: 'CognitiveHome', label: () => t('cognitive.nav.home') },
  { key: CognitiveSectionEnum.BusinessMap, routeName: 'CognitiveBusinessMap', label: () => t('cognitive.nav.businessMap') },
  { key: CognitiveSectionEnum.Scenarios, routeName: 'CognitiveBusinessScenarios', label: () => t('cognitive.nav.scenarios') },
  { key: CognitiveSectionEnum.Metamodel, routeName: 'CognitiveDataSourceAccess', label: () => t('cognitive.nav.shell.dataSourceAccess') },
  { key: CognitiveSectionEnum.Lineage, routeName: 'CognitiveLineage', label: () => t('cognitive.nav.lineage') }
]

import type {
  CollectorConfigContract,
  CollectorDashboardContract,
  CollectorFileItem,
  CollectorHeaderMeta,
  CollectorLight
} from '../types'
import { CollectorLightEnum, FileImportanceEnum, FileTagKindEnum } from '../types'

const MOCK_HEADER: CollectorHeaderMeta = {
  id: 'col-001',
  bucket: 'shuzhiyuangong',
  prefix: 'chanyeduban/',
  totalFiles: 3927,
  fileTypes: 'pdf · docx · xls · ofd · wps',
  locked: true
}

const MOCK_FILES: CollectorFileItem[] = [
  { name: '关于印发《"数据要素×"三年行动计划（2024-2026年）》的通知.pdf', ext: 'pdf', status: CollectorLightEnum.Green, tags: [{ kind: FileTagKindEnum.Domain, value: '百千万工程' }, { kind: FileTagKindEnum.Date, value: '2024-2026' }], importance: FileImportanceEnum.High, profileTime: '06-28 02:14' },
  { name: '(区金融工作局反馈)海洋金融业调研提纲.docx', ext: 'docx', status: CollectorLightEnum.Green, tags: [{ kind: FileTagKindEnum.Department, value: '金融工作局' }, { kind: FileTagKindEnum.Domain, value: '海洋金融' }], importance: FileImportanceEnum.Medium, profileTime: '06-28 02:18' },
  { name: '(三端)20240131福田区2023年年度经济运行分析参考材料.docx', ext: 'docx', status: CollectorLightEnum.Yellow, tags: [{ kind: FileTagKindEnum.Date, value: '2024-01-31' }, { kind: FileTagKindEnum.Domain, value: '经济运行' }, { kind: FileTagKindEnum.Department, value: '三端' }], importance: FileImportanceEnum.High, profileTime: '06-28 03:02 · 待确认' },
  { name: '10.深百千万指发〔2025〕2号…实现"三年初见成效"目标指标.ofd', ext: 'ofd', status: CollectorLightEnum.Red, tags: [{ kind: FileTagKindEnum.DocNumber, value: '深百千万指发〔2025〕2号' }, { kind: FileTagKindEnum.Domain, value: '百千万工程' }], importance: FileImportanceEnum.High, profileTime: '06-28 03:40 · OFD解析失败' },
  { name: '01-20210513 福改委〔2021〕1号 中共福田区委…物业城市改革总体方案.pdf', ext: 'pdf', status: CollectorLightEnum.Green, tags: [{ kind: FileTagKindEnum.DocNumber, value: '福改委〔2021〕1号' }, { kind: FileTagKindEnum.Domain, value: '物业城市' }, { kind: FileTagKindEnum.Date, value: '2021-05-13' }], importance: FileImportanceEnum.High, profileTime: '06-28 01:55' },
  { name: '(征求意见稿)福田区服务业发展调研报告.docx', ext: 'docx', status: CollectorLightEnum.White, tags: [{ kind: FileTagKindEnum.Domain, value: '服务业' }], importance: FileImportanceEnum.Low, profileTime: '— 跳过(低优先)' },
  { name: '1-12月福田区41项指标情况.xlsx', ext: 'xlsx', status: CollectorLightEnum.Green, tags: [{ kind: FileTagKindEnum.Domain, value: '经济运行' }, { kind: FileTagKindEnum.Date, value: '1-12月' }], importance: FileImportanceEnum.Medium, profileTime: '06-28 00:12' },
  { name: '经济运行监测周盘点报告（2025年第15期）.pdf', ext: 'pdf', status: CollectorLightEnum.Yellow, tags: [{ kind: FileTagKindEnum.Domain, value: '经济运行' }, { kind: FileTagKindEnum.Date, value: '2025' }], importance: FileImportanceEnum.Medium, profileTime: '06-28 03:20 · 待确认' },
  { name: '10个街道.pdf', ext: 'pdf', status: CollectorLightEnum.Red, tags: [{ kind: FileTagKindEnum.Domain, value: '街道' }], importance: FileImportanceEnum.Medium, profileTime: '06-28 04:10 · 超时(35MB)' },
  { name: '(福田教育局)…生活垃圾分类工作高质量发展2024年行动计划….docx', ext: 'docx', status: CollectorLightEnum.Green, tags: [{ kind: FileTagKindEnum.Department, value: '教育局' }, { kind: FileTagKindEnum.Domain, value: '垃圾分类' }, { kind: FileTagKindEnum.Date, value: '2024' }], importance: FileImportanceEnum.High, profileTime: '06-28 02:30' },
  { name: '1.关于深化党群服务中心…工作情况汇报_.docx', ext: 'docx', status: CollectorLightEnum.White, tags: [{ kind: FileTagKindEnum.Department, value: '党群中心' }], importance: FileImportanceEnum.Low, profileTime: '— 排队' },
  { name: '0429福田区1-3月招商引资工作情况汇报.docx', ext: 'docx', status: CollectorLightEnum.Green, tags: [{ kind: FileTagKindEnum.Department, value: '招商' }, { kind: FileTagKindEnum.Date, value: '04-29' }, { kind: FileTagKindEnum.Domain, value: '招商' }], importance: FileImportanceEnum.Medium, profileTime: '06-28 01:20' },
  { name: '(区政务和数据局反馈)区活力城区建设指挥部…活力圈高质量发展行动计划.docx', ext: 'docx', status: CollectorLightEnum.Yellow, tags: [{ kind: FileTagKindEnum.Department, value: '政务数据局' }, { kind: FileTagKindEnum.Domain, value: '活力城区' }], importance: FileImportanceEnum.High, profileTime: '06-28 03:50 · 待确认' },
  { name: '0528（托育服务业）附件：服务业行业平台搭建情况一览表.xls', ext: 'xls', status: CollectorLightEnum.White, tags: [{ kind: FileTagKindEnum.Domain, value: '托育服务' }, { kind: FileTagKindEnum.Date, value: '05-28' }], importance: FileImportanceEnum.Low, profileTime: '— 排队' },
  { name: '1.莲花街道2024年法治建设工作总结.pdf', ext: 'pdf', status: CollectorLightEnum.Green, tags: [{ kind: FileTagKindEnum.Department, value: '莲花街道' }, { kind: FileTagKindEnum.Domain, value: '法治建设' }, { kind: FileTagKindEnum.Date, value: '2024' }], importance: FileImportanceEnum.Medium, profileTime: '06-28 02:05' }
]

const MOCK_DASHBOARD: CollectorDashboardContract = {
  totalFiles: 3927,
  completionPercent: 47,
  lights: { green: 1840, yellow: 56, red: 23, white: 2008 },
  byDomain: [
    { name: '百千万工程', count: 902, status: CollectorLightEnum.Green, departments: [{ name: '区教育局', count: 142, status: CollectorLightEnum.Green }, { name: '福田街道', count: 176, status: CollectorLightEnum.Red }, { name: '区发改局', count: 390, status: CollectorLightEnum.Yellow }, { name: '其他部门', count: 194, status: CollectorLightEnum.Green }] },
    { name: '经济运行监测', count: 540, status: CollectorLightEnum.Yellow, departments: [{ name: '区统计局', count: 210, status: CollectorLightEnum.Yellow }, { name: '区发改局', count: 180, status: CollectorLightEnum.Green }, { name: '其他部门', count: 150, status: CollectorLightEnum.White }] },
    { name: '海洋金融业', count: 86, status: CollectorLightEnum.Red, departments: [{ name: '区金融工作局', count: 86, status: CollectorLightEnum.Red }] },
    { name: '物业城市', count: 210, status: CollectorLightEnum.Yellow, departments: [{ name: '福田街道', count: 120, status: CollectorLightEnum.Yellow }, { name: '其他部门', count: 90, status: CollectorLightEnum.Green }] },
    { name: '其他/未分类', count: 2271, status: CollectorLightEnum.White, departments: [{ name: '未识别部门', count: 2271, status: CollectorLightEnum.White }] }
  ],
  byType: [
    { name: 'docx · Word', count: 1640, status: CollectorLightEnum.Green, percent: '78%' },
    { name: 'xls/xlsx · Excel', count: 312, status: CollectorLightEnum.Green, percent: '95%' },
    { name: 'pdf', count: 1820, status: CollectorLightEnum.Yellow, percent: '40%' },
    { name: 'ofd · wps', count: 155, status: CollectorLightEnum.White, percent: '0%' }
  ],
  byDept: [
    { name: '区教育局', count: 142, status: CollectorLightEnum.Green, percent: '91%' },
    { name: '区金融工作局', count: 208, status: CollectorLightEnum.Yellow, percent: '52%' },
    { name: '福田街道', count: 176, status: CollectorLightEnum.Red, percent: '18%' },
    { name: '区发改局', count: 390, status: CollectorLightEnum.Yellow, percent: '44%' },
    { name: '未识别部门', count: 3011, status: CollectorLightEnum.White, percent: '—' }
  ]
}

const MOCK_CONFIG: CollectorConfigContract = {
  taxonomyTree: '领域树（百千万工程 / 经济运行 / 海洋金融 …）',
  typeRoutes: [
    { extensions: '.csv .xls .xlsx', path: '结构化解析 → 表头+类型推断', isLlm: false, note: '确定性，confidence=1.0' },
    { extensions: '.pdf .docx .doc', path: '文档抽取 → LLM 画像', isLlm: true, note: '非确定，conf<1，低置信进盲区' },
    { extensions: '.ofd', path: 'OFD 解析 → 转 text 后 LLM', isLlm: true, note: '需先转可读文本' },
    { extensions: '.wps .未知', path: '兜底 → 尝试解析/标红待人工', isLlm: false, note: '解析失败 → 🔴失败状态' }
  ],
  filenameRules: [
    { tag: '发文单位', pattern: '从发文号前缀/文件名关键词识别机构 + 层级', examples: '粤府〔2024〕12号 → org:广东省人民政府 · level:省', glossaryBind: '← 归一到术语库·机构树' },
    { tag: '日期', pattern: '/(\\d{8})|(\\d{4}[-—]\\d{4})/', examples: '(三端)20240131福田区… → date:2024-01-31' },
    { tag: '发文号', pattern: '/([福粤深]〔\\d{4}〕\\d+号)/', examples: '福改委〔2021〕1号 → docno:福改委〔2021〕1号' },
    { tag: '领域', pattern: '匹配术语库·领域词典', examples: '海洋金融业调研提纲 → domain:海洋金融', glossaryBind: '← 取自术语库' }
  ],
  importanceRules: [
    { level: FileImportanceEnum.High, pattern: '省/市级发文（level = 省 | 市）', note: '粤府/深府发文 → 最高优先级，夜间窗口第一批跑' },
    { level: FileImportanceEnum.High, pattern: '含发文号（红头文件）', note: '匹配：/[福粤深]〔\\d{4}〕\\d+号/ → 有正式文号的优先' },
    { level: FileImportanceEnum.High, pattern: '年度计划/总结/领导批示', note: '关键词：年度计划 · 年度总结 · 领导批示 · 重要指示' },
    { level: FileImportanceEnum.Medium, pattern: '区级发文 · 周报/月报/实施方案', note: '正常排队，无优先级加成' },
    { level: FileImportanceEnum.Low, pattern: '征求意见稿/草稿/重复文件/街道内部材料', note: '关键词：征求意见稿 · 草稿 · 副本 · (copy) → 靠后/跳过' }
  ],
  excludeRules: [
    { kind: '扩展名', pattern: '.tmp · .bak · .swp · .DS_Store · Thumbs.db' },
    { kind: '前缀', pattern: '~$  ·  ._  ·  .~lock', note: 'Office 临时锁文件、macOS 元数据' },
    { kind: '目录', pattern: '__MACOSX/ · .git/ · node_modules/' }
  ],
  llmPrompt: '分析此政务文档：1）识别文档类型（通知/方案/报告/批复）2）提取核心主题与关键词 3）识别涉及部门/领域 4）判断时效性 5）评估知识密度。输出结构化候选，带置信度。',
  llmScope: { metadata: true, content: true, chunking: false },
  confidenceThreshold: 0.75,
  purposeLabels: [
    { id: 'knowledge', label: '知识', downstream: '→ 成图链', color: 'var(--good)' },
    { id: 'data_query', label: '数问', downstream: '→ 数据草图', color: 'var(--graph)' },
    { id: 'rag', label: 'RAG', downstream: '→ 切片索引', color: 'var(--purple)' },
    { id: 'reference', label: '引用', downstream: '→ 全文注入 prompt', color: 'var(--gap)' },
    { id: 'archive', label: '存档', downstream: '→ 不路由', color: 'var(--faint)' }
  ],
  purposeHardRules: [
    { purpose: '数问', condition: '扩展名 = .csv / .xls / .xlsx', note: '结构化表格一定是数问，不需 LLM 判断' },
    { purpose: '存档', condition: '重要性 = 低 且 无发文号', note: '草稿/征求意见稿 → 直接存档，不浪费 LLM 推导' }
  ],
  purposeLlmInstruction: '根据文档内容和结构，判断此文件的用途标签（可多选）：知识（含业务规则/制度/流程）、数问（含指标/统计/报表数据）、RAG（长文档适合切片检索）、引用（短文档可全文注入上下文）、存档（无下游消费价值）。输出 JSON: {purposes: [...], reason: "..."}',
  incrementStrategy: { newFile: '自动入队，按规则分类+排优先级，夜间窗口跑', modifiedFile: '重新 profile（覆盖旧 Dataset）', deletedFile: 'Dataset 标记"源已删除"，保留历史 profile' },
  schedule: { startHour: 22, endHour: 6, quotaPerNight: 500, retryCount: 3 }
}

export function getCollectorHeader(_id: string): CollectorHeaderMeta {
  return MOCK_HEADER
}

export function getCollectorDashboard(_id: string): CollectorDashboardContract {
  return MOCK_DASHBOARD
}

export function getCollectorFiles(_id: string): CollectorFileItem[] {
  return MOCK_FILES
}

export function getCollectorConfig(_id: string): CollectorConfigContract {
  return MOCK_CONFIG
}

export function getWorstLight(statuses: CollectorLight[]): CollectorLight {
  if (statuses.includes(CollectorLightEnum.Red)) return CollectorLightEnum.Red
  if (statuses.includes(CollectorLightEnum.Yellow)) return CollectorLightEnum.Yellow
  if (statuses.includes(CollectorLightEnum.White)) return CollectorLightEnum.White
  return CollectorLightEnum.Green
}

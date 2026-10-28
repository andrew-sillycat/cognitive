/**
 * Employee API 模块 - TypeScript 类型定义
 * @generated 此文件由脚本自动生成,请勿手动修改
 */

/**
 * AIGenInfo
 */
export interface AIGenInfo {
  name?: string;
  description?: string;
  level?: string;
  owner?: string;
}

/**
 * AgentCardDTO
 */
export interface AgentCardDTO {
  name?: string;
  description?: string;
  url?: string;
  provider?: ProviderDTO;
  version?: string;
  capabilities?: CapabilitiesDTO;
  authentication?: AuthenticationDTO;
  skills?: object[];
  documentationUrl?: string;
  defaultInputModes?: string[];
  defaultOutputModes?: string[];
}

/**
 * AuthenticationDTO
 */
export interface AuthenticationDTO {
  schemes?: object[];
  credentials?: object;
}

/**
 * CapabilitiesDTO
 */
export interface CapabilitiesDTO {
  streaming?: boolean;
  pushNotifications?: boolean;
  stateTransitionHistory?: boolean;
}

/**
 * CategoryCountDTO
 */
export interface CategoryCountDTO {
  category?: string;
  count?: number;
}

/**
 * ChunkCreateData
 */
export interface ChunkCreateData {
  chunk_id?: string;
}

/**
 * ChunkInfo
 */
export interface ChunkInfo {
  available_int?: number;
  chunk_id?: string;
  content_with_weight?: string;
  doc_id?: string;
  docnm_kwd?: string;
  image_id?: string;
  important_kwd?: string[];
}

/**
 * ChunkListResponseData
 */
export interface ChunkListResponseData {
  chunks?: ChunkInfo[];
  doc?: DocumentInfo;
  total?: number;
}

/**
 * ConversationRequest
 */
export interface ConversationRequest {
  name?: string;
  members?: string[];
  internetStatus?: boolean;
  deepSearch?: boolean;
  referent?: string;
}

/**
 * CreateFolderRequest
 */
export interface CreateFolderRequest {
  id?: string;
  folder_path?: string;
}

/**
 * DEConvDocument
 */
export interface DEConvDocument {
  id?: string;
  conv?: string;
  type?: string;
  md5?: string;
  filename?: string;
  location?: string;
  createdBy?: string;
  createdAt?: string;
  updatedBy?: string;
  updatedAt?: string;
}

/**
 * DEConvMember
 */
export interface DEConvMember {
  id?: string;
  conv?: string;
  type?: string;
  member?: string;
  joinedAt?: string;
  joinedBy?: string;
}

/**
 * DEConversation
 */
export interface DEConversation {
  id?: string;
  name?: string;
  visitor?: string;
  employee?: string;
  referent?: string;
  detail?: string;
  internetStatus?: boolean;
  deepSearch?: boolean;
  createdAt?: string;
  createdBy?: string;
  updatedAt?: string;
  updatedBy?: string;
  firstEdit?: boolean;
}

/**
 * DECustomize
 */
export interface DECustomize {
  id?: string;
  employee?: string;
  type?: string;
  key?: string;
  value?: string;
  updatedAt?: string;
  updatedBy?: string;
}

/**
 * DEEmployee
 */
export interface DEEmployee {
  id?: string;
  name?: string;
  humanName?: string;
  human?: string;
  company?: string;
  department?: string;
  position?: string;
  positionName?: string;
  avatar?: string;
  status?: string;
  prompt?: string;
  humanPrompt?: string;
  operator?: string;
  catalog?: string;
  industries?: string[];
  industriesName?: string[];
  occupation?: string;
  occupationName?: string;
  workspace?: string;
  description?: string;
  defaultProcess?: JsonNode;
  options?: JsonNode;
  version?: string;
  referenceId?: string;
  themeMetadata?: string;
  secretary?: number;
  organizations?: string[];
  createdAt?: string;
  createdBy?: string;
  createdByName?: string;
  updatedAt?: string;
  updatedBy?: string;
  updatedByName?: string;
  visible?: boolean;
}

/**
 * DEEmployeeDTO
 */
export interface DEEmployeeDTO {
  id?: string;
  name?: string;
  humanName?: string;
  human?: string;
  company?: string;
  department?: string;
  position?: string;
  positionName?: string;
  avatar?: string;
  status?: string;
  prompt?: string;
  humanPrompt?: string;
  operator?: string;
  catalog?: string;
  industries?: string[];
  industriesName?: string[];
  occupation?: string;
  occupationName?: string;
  workspace?: string;
  description?: string;
  defaultProcess?: JsonNode;
  options?: JsonNode;
  version?: string;
  referenceId?: string;
  themeMetadata?: string;
  secretary?: number;
  organizations?: string[];
  createdAt?: string;
  createdBy?: string;
  createdByName?: string;
  updatedAt?: string;
  updatedBy?: string;
  updatedByName?: string;
  socketPath?: string;
  userEmployeeId?: string;
  employeeInstId?: string;
  visible?: boolean;
}

/**
 * DEEmployeeExtra
 */
export interface DEEmployeeExtra {
  id?: string;
  employeeId?: string;
  dataType?: string;
  dataValue?: string;
  createdAt?: string;
  createdBy?: string;
  updatedAt?: string;
  updatedBy?: string;
}

/**
 * DEEmployeeKnowledge
 */
export interface DEEmployeeKnowledge {
  id?: string;
  employee?: string;
  knowledge?: string;
}

/**
 * DEEmployeeMeta
 */
export interface DEEmployeeMeta {
  id?: string;
  employeeId?: string;
  dataValue?: string;
  createdAt?: string;
  updatedAt?: string;
}

/**
 * Stage 静态资源部署信息（多端）
 */
export interface StagesInfo {
  app?: StageItem;
  desktop?: StageItem;
  adaptive?: StageItem;
}

export interface StageItem {
  alias?: string;
  category?: string;
  createdAt?: string;
  createdBy?: string;
  description?: string;
  id: string;
  included?: string;
  location?: string;
  name?: string;
  options?: string;
  status?: string;
  updatedAt?: string;
  updatedBy?: string;
  version?: string;
}

/**
 * DEEmployeeMetaDTO
 */
export interface DEEmployeeMetaDTO {
  name?: string;
  description?: string;
  prompts?: PromptsDTO;
  icon?: string;
  version?: string;
  vendor?: string;
  license?: string;
  workspace?: Record<string, object>;
  files?: object[];
  skills?: Record<string, DENodFlowDTO[]>;
  stages?: StagesInfo;
  flowEngineId?: string;
  tenant_id?: string;
  user_id?: string;
  agent_id?: string;
  agent_type?: string;
  agent_type_id?: string;
  system_prompt?: string;
  knowledge_bases?: KnowledgeBasesDTO;
  creation_time?: string;
  current_status?: string;
  release_time?: string;
  memory_config?: MemoryConfigDTO;
  workspace_config?: WorkspaceConfigDTO;
  integration_config?: IntegrationConfigDTO;
  tool_libraries?: Record<string, Record<string, ToolLibraryDTO>>;
  available_agents?: Record<string, object>;
  service_portal_entry?: string;
  opening_statement?: object[];
  open_api?: object[];
}

/**
 * DEEngMessage
 */
export interface DEEngMessage {
  id?: string;
  createdAt?: string;
  createdBy?: string;
  updatedAt?: string;
  updatedBy?: string;
  group?: string;
  topic?: string;
  async?: boolean;
  source?: string;
  target?: string;
  params?: Record<string, object>;
  segments?: Record<string, object>[];
  sinks?: Record<string, object>;
}

/**
 * DEHistoryMessage
 */
export interface DEHistoryMessage {
  id?: string;
  conv?: string;
  source?: string;
  target?: string;
  segments?: string;
  like?: boolean;
  unlike?: boolean;
  createdAt?: string;
  createdBy?: string;
  updatedAt?: string;
  updatedBy?: string;
  deserializedSegments?: Record<string, object>[];
}

/**
 * DEKPCatalog
 */
export interface DEKPCatalog {
  id?: string;
  account?: string;
  type?: string;
  name?: string;
  employee?: string;
  template?: string;
  parent?: string;
  createdAt?: string;
  createdBy?: string;
  updatedAt?: string;
  updatedBy?: string;
}

/**
 * DEKPDocument
 */
export interface DEKPDocument {
  filename?: string;
  location?: string;
  signedURL?: string;
  size?: number;
  md5?: string;
  id?: string;
  account?: string;
  catalog?: string;
  type?: string;
  name?: string;
  employee?: string;
  koopage?: string;
  createdAt?: string;
  createdBy?: string;
  updatedAt?: string;
  updatedBy?: string;
}

/**
 * DEKnowledgeBase
 */
export interface DEKnowledgeBase {
  id?: string;
  name?: string;
  description?: string;
  avatar?: string;
  category?: string;
  owner?: string;
  kbId?: string;
  createdAt?: string;
  createdBy?: string;
  updatedAt?: string;
  updatedBy?: string;
}

/**
 * DEKnowledgeBaseConfigDTO
 */
export interface DEKnowledgeBaseConfigDTO {
  id?: string;
  enableVectorSearch?: boolean;
  enableHybridSearch?: boolean;
  enableRerank?: boolean;
  rerankId?: string;
  similarityThreshold?: number;
  vectorSimilarityWeight?: number;
  topK?: number;
}

/**
 * DEKnowledgeBaseDTO
 */
export interface DEKnowledgeBaseDTO {
  id?: string;
  name?: string;
  description?: string;
  avatar?: string;
  category?: string;
  owner?: string;
  kbId?: string;
  createdAt?: string;
  createdBy?: string;
  updatedAt?: string;
  updatedBy?: string;
  docNum?: number;
  chunkNum?: number;
}

/**
 * DEKnowledgeBaseDetailDTO
 */
export interface DEKnowledgeBaseDetailDTO {
  id?: string;
  name?: string;
  description?: string;
  avatar?: string;
  category?: string;
  owner?: string;
  kbId?: string;
  createdAt?: string;
  createdBy?: string;
  updatedAt?: string;
  updatedBy?: string;
  createByName?: string;
  updatedByName?: string;
  docNum?: number;
  chunkNum?: number;
}

/**
 * DEKnowledgeBaseDocument
 */
export interface DEKnowledgeBaseDocument {
  id?: string;
  knowledgeBaseId?: string;
  name?: string;
  doc_id?: string;
  parent_path?: string;
  full_path?: string;
  is_folder?: boolean;
  file_size?: number;
  created_at?: string;
  created_by?: string;
  updated_at?: string;
  updated_by?: string;
}

/**
 * DEKnowledgeDTO
 */
export interface DEKnowledgeDTO {
  id?: string;
  name?: string;
  industry?: string;
  occupation?: string;
  position?: string;
  organization?: string;
  department?: string;
  avatar?: string;
  imports?: string;
  separators?: string;
  chunkSize?: number;
  chunkOverlap?: number;
  removeExtraSpaces?: boolean;
  removeUrlsEmails?: boolean;
  embeddings?: string;
  retrieve?: JsonNode;
  desc?: string;
  options?: string;
  version?: string;
  ragId?: string;
  createdAt?: string;
  createdBy?: string;
  updatedAt?: string;
  updatedBy?: string;
  publishedAt?: string;
  publishedBy?: string;
  used?: number;
  level?: string;
  career?: string;
}

/**
 * DEMessage
 */
export interface DEMessage {
  id?: string;
  conv?: string;
  source?: string;
  target?: string;
  content?: JsonNode;
  createdAt?: string;
  createdBy?: string;
  updatedAt?: string;
  updatedBy?: string;
}

/**
 * DENodFlowDTO
 */
export interface DENodFlowDTO {
  id?: string;
  name?: string;
  level?: string;
  owner?: string;
  origin?: string;
  options?: JsonNode;
  description?: string;
  isVisible?: boolean;
  createdAt?: string;
  createdBy?: string;
  updatedAt?: string;
  updatedBy?: string;
  referenceId?: string;
  pathPostfix?: string;
  avatar?: string;
  tools?: Tool[];
  visible?: boolean;
}
/**
 * DEUserKnowledgeCategory
 */
export interface DEUserKnowledgeCategory {
  id?: string;
  user?: string;
  category?: string;
  createdAt?: string;
  createdBy?: string;
}

/**
 * DEUserKnowledgeSettings
 */
export interface DEUserKnowledgeSettings {
  id?: string;
  employeeId?: string;
  userId?: string;
  employeeEnabled?: boolean;
  occupationEnabled?: boolean;
  positionEnabled?: boolean;
  industryEnabled?: boolean;
  industries?: string[];
  createdAt?: string;
  updatedAt?: string;
  createdBy?: string;
  updatedBy?: string;
}

/**
 * DeUserEmployee
 */
export interface DeUserEmployee {
  id?: string;
  userId?: string;
  employeeId?: string;
  installationStatus?: string;
  employeeStatus?: string;
  createdAt?: string;
  createdBy?: string;
  updatedAt?: string;
  updatedBy?: string;
  engineId?: string;
  options?: JsonNode;
}

/**
 * DocumentAggregation
 */
export interface DocumentAggregation {
  count?: number;
  doc_id?: string;
  doc_name?: string;
}

/**
 * DocumentData
 */
export interface DocumentData {
  created_by?: string;
  id?: string;
  kb_id?: string;
  location?: string;
  name?: string;
  parser_config?: ParserConfig;
  parser_id?: string;
  size?: number;
  thumbnail?: string;
  type?: string;
}

/**
 * DocumentInfo
 */
export interface DocumentInfo {
  chunk_num?: number;
  create_date?: string;
  create_time?: number;
  created_by?: string;
  id?: string;
  kb_id?: string;
  location?: string;
  meta_fields?: JsonNode;
  name?: string;
  parser_config?: JsonNode;
  parser_id?: string;
  process_begin_at?: string;
  process_duation?: number;
  progress?: number;
  progress_msg?: string;
  run?: string;
  size?: number;
  source_type?: string;
  status?: string;
  thumbnail?: string;
  token_num?: number;
  type?: string;
  update_date?: string;
  update_time?: number;
  is_folder?: boolean;
  parent_path?: string;
  full_path?: string;
}

/**
 * DocumentListResponseData
 */
export interface DocumentListResponseData {
  docs?: DocumentInfo[];
  total?: number;
}

/**
 * DocumentUploadResponse
 */
export interface DocumentUploadResponse {
  code?: number;
  data?: DocumentData[];
  message?: string;
}

/**
 * EmployeeResponse
 */
export interface EmployeeResponse {
  industry?: KwSource[];
  occupation?: KwSource;
  position?: KwSource;
  human?: KwSource;
  employee?: KwSource;
}

/**
 * EventMessage
 */
export interface EventMessage {
  id?: string;
  bot?: string;
  conv?: string;
  mode?: string;
  type?: string;
  source?: string;
  target?: string;
  targetType?: string;
  segments?: Record<string, object>[];
  emitter?: string;
  createdAt?: number;
  extend?: JsonNode;
  token?: string;
  accountId?: string;
}

/**
 * GetChunkListRequest
 */
export interface GetChunkListRequest {
  doc_id?: string;
  keywords?: string;
  page?: number;
  size?: number;
  available_int?: number;
}

/**
 * IntegrationConfigDTO
 */
export interface IntegrationConfigDTO {
  rag_enabled?: boolean;
  mcp_client_config?: McpClientConfigDTO;
  skill_enabled?: boolean;
  a2a_protocol_enabled?: boolean;
  agent_card?: AgentCardDTO;
}

/**
 * JsonNode
 */
export type JsonNode = {};

/**
 * KnowledgeBaseItemDTO
 */
export interface KnowledgeBaseItemDTO {
  id?: string;
  name?: string;
  description?: string;
  kb_id?: string;
}

/**
 * KnowledgeBasesDTO
 */
export interface KnowledgeBasesDTO {
  human?: KnowledgeBaseItemDTO[];
  employee?: KnowledgeBaseItemDTO[];
  employee_account?: KnowledgeBaseItemDTO[];
  employee_preview?: KnowledgeBaseItemDTO[];
}

/**
 * KwSource
 */
export interface KwSource {
  id?: string;
  name?: string;
  prompt?: string;
  knowledges?: DEKnowledgeDTO[];
  nodFlows?: DENodFlowDTO[];
}

/**
 * Link
 */
export interface Link {
  href?: string;
  templated?: boolean;
}

/**
 * McpClientConfigDTO
 */
export interface McpClientConfigDTO {
  base_url?: string;
}

/**
 * MemoryConfigDTO
 */
export interface MemoryConfigDTO {
  episodic_memory_enabled?: boolean;
  episodic_memory_max_rounds?: number;
  vector_semantic_memory_enabled?: boolean;
  memory_retention_period?: string;
  graph_semantic_memory_enabled?: boolean;
}

/**
 * PageDEKnowledgeBaseDetailDTO
 */
export interface PageDEKnowledgeBaseDetailDTO {
  totalElements?: number;
  totalPages?: number;
  first?: boolean;
  last?: boolean;
  size?: number;
  content?: DEKnowledgeBaseDetailDTO[];
  number?: number;
  sort?: SortObject[];
  numberOfElements?: number;
  pageable?: PageableObject;
  empty?: boolean;
}

/**
 * PageDeUserEmployee
 */
export interface PageDeUserEmployee {
  totalElements?: number;
  totalPages?: number;
  first?: boolean;
  last?: boolean;
  size?: number;
  content?: DeUserEmployee[];
  number?: number;
  sort?: SortObject[];
  numberOfElements?: number;
  pageable?: PageableObject;
  empty?: boolean;
}

/**
 * PageableObject
 */
export interface PageableObject {
  offset?: number;
  sort?: SortObject[];
  pageSize?: number;
  unpaged?: boolean;
  paged?: boolean;
  pageNumber?: number;
}

/**
 * PaginationDEConvMember
 */
export interface PaginationDEConvMember {
  offset?: number;
  limit?: number;
  orders?: Sortable[];
  countable?: boolean;
  total?: number;
  result?: DEConvMember[];
  pageNumber?: number;
}

/**
 * PaginationDEConversation
 */
export interface PaginationDEConversation {
  offset?: number;
  limit?: number;
  orders?: Sortable[];
  countable?: boolean;
  total?: number;
  result?: DEConversation[];
  pageNumber?: number;
}

/**
 * PaginationDEKPDocument
 */
export interface PaginationDEKPDocument {
  offset?: number;
  limit?: number;
  orders?: Sortable[];
  countable?: boolean;
  total?: number;
  result?: DEKPDocument[];
  pageNumber?: number;
}

/**
 * ParserConfig
 */
export interface ParserConfig {
  pages?: number[][];
}

/**
 * PromptsDTO
 */
export interface PromptsDTO {
  human?: string;
  industry?: string[];
  occupation?: string;
  position?: string;
}

/**
 * ProviderDTO
 */
export interface ProviderDTO {
  organization?: string;
  url?: string;
}

/**
 * QueryInfo
 */
export interface QueryInfo {
  cleaned_query?: string;
  original_query?: string;
}

/**
 * RAGFlowChunkBatchDeleteRequest
 */
export interface RAGFlowChunkBatchDeleteRequest {
  chunk_ids?: string[];
  doc_id?: string;
}

/**
 * RAGFlowChunkCreateRequest
 */
export interface RAGFlowChunkCreateRequest {
  content_with_weight?: string;
  important_kwd?: string[];
  question_kwd?: string[];
  tag_feas?: Record<string, object>;
  available_int?: number;
  doc_id?: string;
}

/**
 * RAGFlowChunkEditRequest
 */
export interface RAGFlowChunkEditRequest {
  content_with_weight?: string;
  important_kwd?: string[];
  question_kwd?: string[];
  tag_feas?: Record<string, object>;
  available_int?: number;
  doc_id?: string;
  chunk_id?: string;
}

/**
 * RAGFlowChunkSwitchRequest
 */
export interface RAGFlowChunkSwitchRequest {
  chunk_ids?: string[];
  available_int?: number;
  doc_id?: string;
}

/**
 * RAGFlowDocumentDeleteRequest
 */
export interface RAGFlowDocumentDeleteRequest {
  doc_id?: string[];
}

/**
 * RAGFlowDocumentInfosRequest
 */
export interface RAGFlowDocumentInfosRequest {
  doc_ids?: string[];
}

/**
 * RAGFlowDocumentRenameRequest
 */
export interface RAGFlowDocumentRenameRequest {
  doc_id?: string;
  name?: string;
}

/**
 * RAGFlowRetrievalResponse
 */
export interface RAGFlowRetrievalResponse {
  code?: number;
  data?: RetrievalResponseData;
  message?: string;
}

/**
 * ReasoningProcess
 */
export interface ReasoningProcess {
  filtering_method?: string;
  original_question?: string;
  retry_config?: RetryConfig;
  rewritten_question?: string;
  sub_questions?: string[];
}

/**
 * ReplyBaseChunkCreateData
 */
export interface ReplyBaseChunkCreateData {
  code?: string;
  message?: string;
  data?: ChunkCreateData;
}

/**
 * ReplyBaseChunkListResponseData
 */
export interface ReplyBaseChunkListResponseData {
  code?: string;
  message?: string;
  data?: ChunkListResponseData;
}

/**
 * ReplyBaseDEEmployeeExtra
 */
export interface ReplyBaseDEEmployeeExtra {
  code?: string;
  message?: string;
  data?: DEEmployeeExtra;
}

/**
 * ReplyBaseDEEmployeeMeta
 */
export interface ReplyBaseDEEmployeeMeta {
  code?: string;
  message?: string;
  data?: DEEmployeeMeta;
}

/**
 * ReplyBaseDEKnowledgeBase
 */
export interface ReplyBaseDEKnowledgeBase {
  code?: string;
  message?: string;
  data?: DEKnowledgeBase;
}

/**
 * ReplyBaseDEKnowledgeBaseConfigDTO
 */
export interface ReplyBaseDEKnowledgeBaseConfigDTO {
  code?: string;
  message?: string;
  data?: DEKnowledgeBaseConfigDTO;
}

/**
 * ReplyBaseDEKnowledgeBaseDTO
 */
export interface ReplyBaseDEKnowledgeBaseDTO {
  code?: string;
  message?: string;
  data?: DEKnowledgeBaseDTO;
}

/**
 * ReplyBaseDEKnowledgeBaseDocument
 */
export interface ReplyBaseDEKnowledgeBaseDocument {
  code?: string;
  message?: string;
  data?: DEKnowledgeBaseDocument;
}

/**
 * ReplyBaseDEUserKnowledgeSettings
 */
export interface ReplyBaseDEUserKnowledgeSettings {
  code?: string;
  message?: string;
  data?: DEUserKnowledgeSettings;
}

/**
 * ReplyBaseDocumentListResponseData
 */
export interface ReplyBaseDocumentListResponseData {
  code?: string;
  message?: string;
  data?: DocumentListResponseData;
}

/**
 * ReplyBaseDocumentUploadResponse
 */
export interface ReplyBaseDocumentUploadResponse {
  code?: string;
  message?: string;
  data?: DocumentUploadResponse;
}

/**
 * ReplyBaseInteger
 */
export interface ReplyBaseInteger {
  code?: string;
  message?: string;
  data?: number;
}

/**
 * ReplyBaseListCategoryCountDTO
 */
export interface ReplyBaseListCategoryCountDTO {
  code?: string;
  message?: string;
  data?: CategoryCountDTO[];
}

/**
 * ReplyBaseListDEUserKnowledgeCategory
 */
export interface ReplyBaseListDEUserKnowledgeCategory {
  code?: string;
  message?: string;
  data?: DEUserKnowledgeCategory[];
}

/**
 * ReplyBaseListDocumentInfo
 */
export interface ReplyBaseListDocumentInfo {
  code?: string;
  message?: string;
  data?: DocumentInfo[];
}

/**
 * ReplyBasePageDEKnowledgeBaseDetailDTO
 */
export interface ReplyBasePageDEKnowledgeBaseDetailDTO {
  code?: string;
  message?: string;
  data?: PageDEKnowledgeBaseDetailDTO;
}

/**
 * ReplyBaseRAGFlowRetrievalResponse
 */
export interface ReplyBaseRAGFlowRetrievalResponse {
  code?: string;
  message?: string;
  data?: RAGFlowRetrievalResponse;
}

/**
 * ReplyBaseSemanticSearchResponseData
 */
export interface ReplyBaseSemanticSearchResponseData {
  code?: string;
  message?: string;
  data?: SemanticSearchResponseData;
}

/**
 * ReplyBaseString
 */
export interface ReplyBaseString {
  code?: string;
  message?: string;
  data?: string;
}

/**
 * ReplyBaseUserKnowledgeSettingsResponse
 */
export interface ReplyBaseUserKnowledgeSettingsResponse {
  code?: string;
  message?: string;
  data?: UserKnowledgeSettingsResponse;
}

/**
 * ReplyBaseVoid
 */
export interface ReplyBaseVoid {
  code?: string;
  message?: string;
  data?: object;
}

/**
 * ReplyObject
 */
export interface ReplyObject {
  code?: number;
  message?: string;
  data?: object;
}

/**
 * ReplyString
 */
export interface ReplyString {
  code?: number;
  message?: string;
  data?: string;
}

/**
 * RetrievalChunkInfo
 */
export interface RetrievalChunkInfo {
  chunk_id?: string;
  content_ltks?: string;
  content_with_weight?: string;
  doc_id?: string;
  docnm_kwd?: string;
  image_id?: string;
  important_kwd?: string[];
  kb_id?: string;
  positions?: number[][];
  similarity?: number;
  term_similarity?: number;
  vector_similarity?: number;
}

/**
 * RetrievalResponseData
 */
export interface RetrievalResponseData {
  chunks?: RetrievalChunkInfo[];
  doc_aggs?: DocumentAggregation[];
  labels?: object;
  reasoning_process?: ReasoningProcess;
  total?: number;
}

/**
 * RetrievalTestRequest
 */
export interface RetrievalTestRequest {
  question?: string;
  id?: string;
  kb_id?: string;
  similarity_threshold?: number;
  vector_similarity_weight?: number;
  rerank_id?: string;
  enable_vector_search?: boolean;
  enable_hybrid_search?: boolean;
  enable_rerank?: boolean;
  top_k?: number;
  doc_ids?: string[];
  page?: number;
  size?: number;
}

/**
 * RetryConfig
 */
export interface RetryConfig {
  enabled?: boolean;
  max_retries?: number;
}

/**
 * SearchMethods
 */
export interface SearchMethods {
  embedding_search?: boolean;
  query_preprocessing?: boolean;
  title_search?: boolean;
}

/**
 * SecretaryInstallTask
 */
export interface SecretaryInstallTask {
  id?: string;
  employeeId?: string;
  status?: "PENDING" | "RUNNING" | "COMPLETED" | "FAILED" | "PAUSED";
  currentPage?: number;
  totalPages?: number;
  processedCount?: number;
  totalCount?: number;
  errorMessage?: string;
  createdAt?: string;
  updatedAt?: string;
  completedAt?: string;
  retryCount?: number;
}

/**
 * SemanticSearchDocument
 */
export interface SemanticSearchDocument {
  create_time?: number;
  id?: string;
  name?: string;
  size?: number;
  type?: string;
  update_time?: number;
}

/**
 * SemanticSearchRequest
 */
export interface SemanticSearchRequest {
  query?: string;
  ids?: string[];
  kb_ids?: string[];
}

/**
 * SemanticSearchResponseData
 */
export interface SemanticSearchResponseData {
  documents?: SemanticSearchDocument[];
  query_info?: QueryInfo;
  search_methods?: SearchMethods;
  total?: number;
}

/**
 * ServiceInstance
 */
export interface ServiceInstance {
  scheme?: string;
  host?: string;
  port?: number;
  uri?: string;
  metadata?: Record<string, string>;
  instanceId?: string;
  secure?: boolean;
  serviceId?: string;
}

/**
 * SkillsOrderDTO
 */
export interface SkillsOrderDTO {
  owner?: string;
  orderedItems?: SkillsOrderItemDTO[];
}

/**
 * SkillsOrderItemDTO
 */
export interface SkillsOrderItemDTO {
  id?: string;
  name?: string;
  type?: string;
  instId?: string;
  order?: number;
}

/**
 * SortObject
 */
export interface SortObject {
  direction?: string;
  nullHandling?: string;
  ascending?: boolean;
  property?: string;
  ignoreCase?: boolean;
}

/**
 * Sortable
 */
export interface Sortable {
  name?: string;
  type?: "ASC" | "DESC";
}

/**
 * SseEmitter
 */
export interface SseEmitter {
  timeout?: number;
}

/**
 * Tool
 */
export interface Tool {
  name?: string;
  title?: string;
  description?: string;
  inputSchema?: JsonNode;
}

/**
 * ToolLibraryDTO
 */
export interface ToolLibraryDTO {
  id?: string;
  name?: string;
  alias?: string;
  description?: string;
  tools?: JsonNode;
  config?: JsonNode;
  toolForms?: JsonNode;
  inputSchema?: JsonNode;
  toolsJson?: JsonNode;
  runConfig?: string;
  endpoint?: string;
  skill?: boolean;
  transport_type?: string;
}

/**
 * UpdateConversationPayload
 */
export interface UpdateConversationPayload {
  internetStatus?: boolean;
  deepSearch?: boolean;
  name?: string;
}

/**
 * UpdateUserKnowledgeCategoryRequest
 */
export interface UpdateUserKnowledgeCategoryRequest {
  category_list?: string[];
}

/**
 * UserDTO
 */
export interface UserDTO {
  id?: string;
  login?: string;
}

/**
 * UserKnowledgeSettingsRequest
 */
export interface UserKnowledgeSettingsRequest {
  employeeId?: string;
  employeeEnabled?: boolean;
  occupationEnabled?: boolean;
  positionEnabled?: boolean;
  industryEnabled?: boolean;
  industries?: string[];
}

/**
 * UserKnowledgeSettingsResponse
 */
export interface UserKnowledgeSettingsResponse {
  employeeId?: string;
  employeeEnabled?: boolean;
  occupationEnabled?: boolean;
  positionEnabled?: boolean;
  industryEnabled?: boolean;
  industries?: string[];
}

/**
 * WorkspaceConfigDTO
 */
export interface WorkspaceConfigDTO {
  initial_prompt?: string;
  memory_retrieval_prompt?: string;
  decision_planning_prompt?: string;
  context_window_size?: number;
  predefined_plan?: string;
  plan_status?: string;
}

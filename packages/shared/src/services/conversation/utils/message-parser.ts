/**
 * 消息解析工具
 *
 * 负责解析 SSE 流式数据,判断消息是否需要拼接
 */

import { createLogger } from '@dintal/common'
import {
  type Message,
  type MessageInputType,
  MessageInputTypeEnum,
  MessageOutputTypeEnum,
  MessageRoleEnum,
  type MessageSegment
} from '../types'
import { marked } from './marked-config'

const logger = createLogger('MessageParser')

/**
 * 使用 marked 处理 Markdown 内容
 * 将 Markdown 文本转换为 HTML
 *
 * @param content - Markdown 文本
 * @returns HTML 字符串
 */
export function processMarkdown(content: string): string {
  if (!content) return ''

  // 1. 先替换注释格式
  let text = content.replace(/\[\^([^\]]+)\]/g, '【^$1】')

  // 2. 统一换行符
  text = text.replace(/\\n/g, '\n')

  // 3. 修复链接后多余的反斜杠（如 http://xxx.com\n 或 http://xxx.com\r\n）
  text = text.replace(/(https?:\/\/[^\s]+)\\(?=\n)/g, '$1')

  // 4. 传给 marked (使用全局配置)
  return marked.parse(text) as string
}

/**
 * 判断两个消息段落是否可以拼接
 *
 * 拼接规则:
 * 1. 类型相同
 * 2. 角色相同
 * 3. 都是文本或思考类型 (out-texts, out-thinkings)
 * 4. 连续出现 (通过 turnId 判断)
 *
 * @param prev - 前一个消息段落
 * @param current - 当前消息段落
 * @returns 是否可以拼接
 */
export function canMergeSegments(prev: MessageSegment, current: MessageSegment): boolean {
  // 类型和角色必须相同
  if (prev.type !== current.type || prev.role !== current.role) {
    return false
  }

  // 只有文本和思考类型可以拼接
  const mergeableTypes = [MessageOutputTypeEnum.Texts, MessageOutputTypeEnum.Thinkings]
  if (!mergeableTypes.includes(prev.type as any)) {
    return false
  }

  // turnId 相同表示同一轮对话
  if (prev.turnId && current.turnId && prev.turnId === current.turnId) {
    return true
  }

  return false
}

/**
 * 合并两个消息段落
 *
 * @param prev - 前一个消息段落
 * @param current - 当前消息段落
 * @returns 合并后的消息段落
 */
export function mergeSegments(prev: MessageSegment, current: MessageSegment): MessageSegment {
  return {
    ...prev,
    content: prev.content + current.content,
    timestamp: current.timestamp || prev.timestamp,
    metadata: {
      ...prev.metadata,
      ...current.metadata
    }
  }
}

/**
 * 将消息段落添加到消息列表
 *
 * 自动处理消息拼接逻辑
 *
 * @param messages - 现有消息列表
 * @param segment - 新增的消息段落
 * @returns 更新后的消息列表
 */
export function addSegmentToMessages(messages: Message[], segment: MessageSegment): Message[] {
  const newMessages = [...messages]

  // 1. 如果消息列表为空,创建新消息
  if (newMessages.length === 0) {
    return [
      {
        id: generateMessageId(),
        role: segment.role,
        segments: [segment],
        createdAt: new Date(),
        isStreaming: true
      }
    ]
  }

  // 2. 获取最后一条消息
  const lastMessage = newMessages[newMessages.length - 1]
  if (!lastMessage) {
    // 这个分支理论上不会执行,因为上面已经判断了 length
    return newMessages
  }

  // 3. 如果角色不同,创建新消息
  if (lastMessage.role !== segment.role) {
    newMessages.push({
      id: generateMessageId(),
      role: segment.role,
      segments: [segment],
      createdAt: new Date(),
      isStreaming: true
    })
    return newMessages
  }

  // 4. 角色相同,尝试拼接到最后一个 segment
  const lastSegment = lastMessage.segments[lastMessage.segments.length - 1]

  if (lastSegment && canMergeSegments(lastSegment, segment)) {
    // 拼接内容
    lastMessage.segments[lastMessage.segments.length - 1] = mergeSegments(lastSegment, segment)
  } else {
    // 添加新 segment
    lastMessage.segments.push(segment)
  }

  return newMessages
}

/**
 * 标记消息流式传输完成
 *
 * @param messages - 消息列表
 * @param messageId - 消息 ID (可选,默认标记最后一条)
 * @returns 更新后的消息列表
 */
export function markMessageStreamingEnd(messages: Message[], messageId?: string): Message[] {
  const newMessages = [...messages]

  if (messageId) {
    const index = newMessages.findIndex(msg => msg.id === messageId)
    if (index !== -1) {
      const msg = newMessages[index]
      if (!msg) return newMessages

      newMessages[index] = {
        id: msg.id,
        role: msg.role,
        segments: msg.segments,
        createdAt: msg.createdAt,
        isStreaming: false
      }
    }
  } else {
    // 标记最后一条消息
    if (newMessages.length > 0) {
      const lastIndex = newMessages.length - 1
      const msg = newMessages[lastIndex]
      if (!msg) return newMessages

      newMessages[lastIndex] = {
        id: msg.id,
        role: msg.role,
        segments: msg.segments,
        createdAt: msg.createdAt,
        isStreaming: false
      }
    }
  }

  return newMessages
}

/**
 * 生成消息唯一 ID
 */
export function generateMessageId(): string {
  return `msg_${Date.now()}_${Math.random().toString(36).substring(2, 9)}`
}

/**
 * 解析 SSE 数据
 *
 * @param data - SSE 数据字符串
 * @returns 解析后的对象
 */
export function parseSSEData(data: string): Record<string, unknown> | null {
  try {
    // 移除可能的 "data: " 前缀
    const cleanData = data.startsWith('data: ') ? data.slice(6) : data

    // 跳过 SSE 注释 (以 : 开头)
    if (cleanData.startsWith(':')) {
      return null
    }

    // OpenAI 风格的结束标记
    if (cleanData === '[DONE]') {
      return { event: 'done' }
    }

    return JSON.parse(cleanData)
  } catch (error) {
    // 注意: 当 SSE 流式传输大 JSON 时,会被分包传输,第一个 chunk 解析失败是正常现象
    // 只有当完整的 JSON 数据到达后才会解析成功
    logger.debug('SSE data parse failed (may be chunked JSON)', {
      dataLength: data.length,
      dataPreview: data.substring(0, 100) + (data.length > 100 ? '...' : '')
    })
    return null
  }
}

/**
 * 创建用户消息
 *
 * @param content - 消息内容
 * @param turnId - Turn ID
 * @returns 用户消息
 */
export function createUserMessage(content: string, turnId?: string): Message {
  return {
    id: generateMessageId(),
    role: MessageRoleEnum.User,
    segments: [
      {
        type: MessageInputTypeEnum.Texts,
        role: MessageRoleEnum.User,
        content,
        turnId,
        timestamp: new Date().toISOString()
      }
    ],
    createdAt: new Date(),
    isStreaming: false
  }
}

/**
 * 从 API Segments 创建用户消息 (包含文本+文件)
 *
 * @param segments - API 层的 MessageSegmentPayload 数组
 * @param turnId - Turn ID
 * @returns 用户消息
 */
export function createUserMessageFromSegments(
  segments: Array<{ type: string; [key: string]: unknown }>,
  turnId?: string
): Message {
  const timestamp = new Date().toISOString()

  // 将 API Segments 转换为 UI MessageSegment
  const messageSegments: MessageSegment[] = segments.map(seg => {
    const rawContent = seg[seg.type]

    // 文本类型直接使用字符串, 文件类型(数组)转为 JSON
    const content = typeof rawContent === 'string' ? rawContent : JSON.stringify(rawContent)

    return {
      type: seg.type as MessageInputType,
      role: MessageRoleEnum.User,
      content,
      turnId,
      timestamp
    }
  })

  return {
    id: generateMessageId(),
    role: MessageRoleEnum.User,
    segments: messageSegments,
    createdAt: new Date(),
    isStreaming: false
  }
}

/**
 * 创建 Assistant 空消息 (用于流式传输开始)
 *
 * @returns Assistant 消息
 */
export function createAssistantPlaceholder(): Message {
  return {
    id: generateMessageId(),
    role: MessageRoleEnum.Assistant,
    segments: [],
    createdAt: new Date(),
    isStreaming: true
  }
}

/**
 * 将历史记录项转换为 MessageSegment
 *
 * @param rawSegment - 原始 segment 数据
 * @returns MessageSegment 或 null
 */
function parseHistorySegment(rawSegment: Record<string, unknown>): MessageSegment | null {
  const type = rawSegment.type as string

  // 根据 type 提取内容
  if (type && rawSegment[type]) {
    const content = rawSegment[type]

    // 判断角色
    const role = type.startsWith('in-') ? MessageRoleEnum.User : MessageRoleEnum.Assistant

    return {
      type: type as any,
      role,
      content: typeof content === 'string' ? content : JSON.stringify(content),
      timestamp: rawSegment.timestamp as string | undefined
    }
  }

  return null
}

/**
 * 查找并匹配 ToolStarted
 *
 * 【工具匹配逻辑】从 segments 中找到最近一个未完成的同名工具
 * 注意: tool_interaction_id 是全局递增流水号,不能用来匹配
 * 正确匹配: 按 tool_name 匹配,找最近的未完成工具
 *
 * @param segments - Segment 数组
 * @param toolFinishedData - ToolFinished 的数据 (包含 tool_name)
 * @returns 匹配到的 ToolStarted 索引,未找到返回 -1
 */
export function findMatchingToolStarted(
  segments: MessageSegment[],
  toolFinishedData: { tool_name: string; [key: string]: any }
): number {
  const toolName = toolFinishedData.tool_name

  logger.info('[findMatchingToolStarted] Searching for tool:', {
    toolName,
    totalSegments: segments.length
  })

  // 从后往前查找最近一个未完成 或 自动完成 的同名工具 ToolStarted
  for (let i = segments.length - 1; i >= 0; i--) {
    const seg: any = segments[i]
    if (seg.type === MessageOutputTypeEnum.ToolStarted) {
      logger.info('[findMatchingToolStarted] Found toolStarted at index:', {
        index: i,
        _isFinished: seg._isFinished,
        isAutoCompleted: seg._finishedData?.auto_completed
      })

      // 跳过已真正完成的工具 (非自动完成)
      // 允许匹配: 未完成的工具 或 自动完成的工具
      if (seg._isFinished && !seg._finishedData?.auto_completed) {
        logger.info('[findMatchingToolStarted] Skipping truly finished tool at index:', i)
        continue
      }

      try {
        const startedData = JSON.parse(seg.content)
        logger.info('[findMatchingToolStarted] Checking tool name:', {
          index: i,
          startedToolName: startedData.tool_name,
          finishedToolName: toolName,
          matches: startedData.tool_name === toolName
        })

        if (startedData.tool_name === toolName) {
          logger.info('[findMatchingToolStarted] Match found at index:', i)
          return i
        }
      } catch (error) {
        logger.error(
          '[findMatchingToolStarted] Failed to parse segment content at index:',
          i,
          error
        )
      }
    }
  }

  logger.warn('[findMatchingToolStarted] No match found for tool:', toolName)
  return -1
}

/**
 * 将历史记录响应转换为 Message 数组
 *
 * 【关键优化】按 turn_id 合并消息,统一流式输出和历史记录的数据结构
 * - 流式输出: 我们创建 1 个 assistantMessage,所有 segments 追加进去
 * - 历史记录: 后端返回 N 个历史项 → 按 turn_id 合并为 1 个 Message
 *
 * 这样可以避免跨消息匹配 ToolStarted 和 ToolFinished 的问题
 *
 * @param historyItems - API 返回的历史记录项数组
 * @returns Message 数组
 */
export function convertHistoryToMessages(
  historyItems: Array<{
    id: string
    code: number
    data: {
      status: string
      segments: Record<string, unknown>[]
      timestamp: string
    }
    turn_id?: string | unknown
  }>
): Message[] {
  // 第一步: 按 turn_id 分组 (key: turn_id, value: 该轮的所有历史项)
  const turnGroups = new Map<string, typeof historyItems>()

  for (const item of historyItems) {
    const turnId = (item.turn_id as string) || 'no-turn-id'

    if (!turnGroups.has(turnId)) {
      turnGroups.set(turnId, [])
    }
    turnGroups.get(turnId)?.push(item)
  }

  // 第二步: 每个 turn_id 组转换为 Message 数组
  const messages: Message[] = []

  for (const [turnId, groupItems] of turnGroups.entries()) {
    // 收集该 turn 下的所有 segments
    const allSegments: MessageSegment[] = []

    for (const item of groupItems) {
      const { data } = item

      if (!data.segments || !Array.isArray(data.segments)) {
        continue
      }

      // 解析当前历史项的所有 segments
      for (const rawSegment of data.segments) {
        const segment = parseHistorySegment(rawSegment)
        if (segment) {
          // 添加 turnId
          segment.turnId = turnId !== 'no-turn-id' ? turnId : undefined
          allSegments.push(segment)
        }
      }
    }

    // 第三步: 按角色分组创建消息 (同一 turn 内可能有 user + assistant)
    if (allSegments.length > 0) {
      let currentRole = allSegments[0]?.role
      let currentSegments: MessageSegment[] = []

      for (const segment of allSegments) {
        if (segment.role === currentRole) {
          currentSegments.push(segment)
        } else {
          // 角色变化,创建新消息
          if (currentSegments.length > 0 && currentRole) {
            messages.push({
              id: generateMessageId(),
              role: currentRole,
              segments: currentSegments,
              createdAt: new Date(groupItems[0]?.data.timestamp || Date.now()),
              isStreaming: false
            })
          }
          currentRole = segment.role
          currentSegments = [segment]
        }
      }

      // 处理最后一组
      if (currentSegments.length > 0 && currentRole) {
        messages.push({
          id: generateMessageId(),
          role: currentRole,
          segments: currentSegments,
          createdAt: new Date(groupItems[0]?.data.timestamp || Date.now()),
          isStreaming: false
        })
      }
    }
  }

  logger.info('Converted history to messages', {
    historyItemCount: historyItems.length,
    turnCount: turnGroups.size,
    messageCount: messages.length
  })

  return messages
}

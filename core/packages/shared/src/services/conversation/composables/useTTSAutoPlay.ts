/**
 * TTS 自动播放 Composable
 * 监听 AI 返回的 out-texts-audio 消息,自动调用 TTS 服务播报
 */

import { onMounted, onUnmounted } from 'vue'
import { createLogger } from '@dintal/common'
import { conversationEventBus, ConversationEvents } from '../events'
import { MessageOutputTypeEnum } from '../types'
import { useTTSPlayer, type TTSPlayerOptions } from '../../tts'

const logger = createLogger('useTTSAutoPlay')

/**
 * TTS 自动播放选项
 */
export interface TTSAutoPlayOptions extends TTSPlayerOptions {
	/** 是否启用自动播放 (默认 true) */
	enabled?: boolean
	/** TTS API 基础 URL (可选) */
	apiBaseUrl?: string
}

/**
 * TTS 自动播放
 *
 * 使用示例:
 * ```typescript
 * const { isPlaying, stop } = useTTSAutoPlay({
 *   onError: (error) => {
 *     showToast({ message: error.message, type: 'fail' })
 *   }
 * })
 * ```
 */
export function useTTSAutoPlay(options: TTSAutoPlayOptions = {}) {
	const { enabled = true, apiBaseUrl, ...playerOptions } = options

	// 创建 TTS 播放器
	const ttsPlayer = useTTSPlayer(playerOptions)

	/**
	 * 处理 out-texts-audio 消息
	 */
	function handleTextAudioSegment(event: any) {
		if (!enabled) {
			logger.info('TTS 自动播报已禁用')
			return
		}

		const { segment } = event

		// 检查消息类型
		if (segment.type !== MessageOutputTypeEnum.TextsAudio) {
			return
		}

		const text = segment.content
		if (!text || typeof text !== 'string') {
			logger.warn('out-texts-audio 消息内容为空或格式错误', { segment })
			return
		}

		logger.info('收到 out-texts-audio 消息,开始播报', { text: text.substring(0, 50) })

		// 调用 TTS 播放器播报
		ttsPlayer.play({
			text
		})
	}

	// 保存 off 函数
	let offHandler: (() => void) | null = null

	// 挂载时监听事件
	onMounted(() => {
		logger.info('TTS 自动播报已启用')
		offHandler = conversationEventBus.on(ConversationEvents.SegmentReceived, handleTextAudioSegment)
	})

	// 卸载时移除监听
	onUnmounted(() => {
		logger.info('TTS 自动播报已停止')
		if (offHandler) {
			offHandler()
		}
		ttsPlayer.stop()
	})

	return {
		// 状态
		status: ttsPlayer.status,
		isPlaying: ttsPlayer.isPlaying,
		isLoading: ttsPlayer.isLoading,

		// 方法
		stop: ttsPlayer.stop,
		pause: ttsPlayer.pause,
		resume: ttsPlayer.resume
	}
}

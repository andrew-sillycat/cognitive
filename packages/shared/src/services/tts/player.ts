/**
 * TTS 播放器 Composable
 * 提供 TTS 合成和播放功能
 */

import { ref } from 'vue'
import { Capacitor } from '@capacitor/core'
import { createLogger } from '@dintal/common'
import { NativeTTS } from 'native-tts'
import type { TTSError, TTSPlayStatus, TTSSynthesizeRequest } from './types'
import { ttsService } from './service'

const logger = createLogger('useTTSPlayer')

/**
 * TTS 播放器选项
 */
export interface TTSPlayerOptions {
	/** 错误回调 */
	onError?: (error: TTSError) => void
	/** 播放开始回调 */
	onPlayStart?: () => void
	/** 播放结束回调 */
	onPlayEnd?: () => void
	/** 播放暂停回调 */
	onPause?: () => void
	/** 播放恢复回调 */
	onResume?: () => void
}

/**
 * TTS 播放器
 */
export function useTTSPlayer(options: TTSPlayerOptions = {}) {
	const { onError, onPlayStart, onPlayEnd, onPause, onResume } = options

	const status = ref<TTSPlayStatus>('idle')
	const isPlaying = ref(false)
	const isLoading = ref(false)

	let audioElement: HTMLAudioElement | null = null
	let currentAudioUrl: string | null = null
	let usingNativeTTS = false
	let nativeWatchdog: ReturnType<typeof setTimeout> | null = null
	let audioWatchdog: ReturnType<typeof setTimeout> | null = null

	const AUDIO_WATCHDOG_MS = 5000

	function clearAudioWatchdog(): void {
		if (audioWatchdog) {
			clearTimeout(audioWatchdog)
			audioWatchdog = null
		}
	}

	function startAudioWatchdog(): void {
		clearAudioWatchdog()
		audioWatchdog = setTimeout(() => {
			if (!audioElement || usingNativeTTS) return
			logger.warn('Audio watchdog 触发，强制结束（未收到 onended/onerror 事件）')
			status.value = 'idle'
			isPlaying.value = false
			isLoading.value = false
			onPlayEnd?.()
			cleanup()
		}, AUDIO_WATCHDOG_MS)
	}

	function clearNativeWatchdog(): void {
		if (nativeWatchdog) {
			clearTimeout(nativeWatchdog)
			nativeWatchdog = null
		}
	}

	/**
	 * 原生路径兜底：原生引擎的完成/出错事件是唯一能重置状态的入口，一旦丢失就会永久卡死。
	 * 这里按文本长度估算上限，到点用 isSpeaking() 复核：仍在朗读则续期，否则强制结束。
	 */
	function startNativeWatchdog(text: string): void {
		clearNativeWatchdog()
		const estimatedMs = Math.max(8000, text.length * 500) + 5000
		nativeWatchdog = setTimeout(async () => {
			if (!usingNativeTTS) return
			try {
				const { speaking } = await NativeTTS.isSpeaking()
				if (speaking) {
					startNativeWatchdog(text)
					return
				}
			} catch {
				// isSpeaking 失败时按已结束处理
			}
			logger.warn('Native TTS watchdog 触发，强制结束（未收到 speakingFinished 事件）')
			usingNativeTTS = false
			status.value = 'idle'
			isPlaying.value = false
			isLoading.value = false
			onPlayEnd?.()
		}, estimatedMs)
	}

	if (Capacitor.isNativePlatform()) {
		NativeTTS.addListener('speakingFinished', () => {
			if (usingNativeTTS) {
				clearNativeWatchdog()
				usingNativeTTS = false
				status.value = 'idle'
				isPlaying.value = false
				onPlayEnd?.()
				logger.info('Native TTS playback ended')
			}
		})
		NativeTTS.addListener('speakingError', (error) => {
			if (usingNativeTTS) {
				clearNativeWatchdog()
				usingNativeTTS = false
				status.value = 'error'
				isPlaying.value = false
				isLoading.value = false
				const ttsError: TTSError = {
					code: 'TTS_NATIVE_ERROR',
					message: error.message
				}
				onError?.(ttsError)
				logger.error('Native TTS error', error)
			}
		})
	}

	/**
	 * 播放文本
	 */
	async function play(request: TTSSynthesizeRequest): Promise<void> {
		try {
			stop()

			status.value = 'loading'
			isLoading.value = true

			logger.info('Starting TTS playback', { text: request.text.substring(0, 50) })

			const result = await ttsService.synthesize(request)

			if (result.type === 'native') {
				// 先标记再 speak：确保任何 speakingFinished/speakingError 事件到达时
				// usingNativeTTS 已为 true，不会被监听守卫吞掉
				usingNativeTTS = true
				status.value = 'playing'
				isPlaying.value = true
				isLoading.value = false
				onPlayStart?.()
				startNativeWatchdog(result.text)
				logger.info('Native TTS playback started')
				await NativeTTS.speak({
					text: result.text,
					language: result.language,
					rate: result.rate
				})
				return
			}

			currentAudioUrl = URL.createObjectURL(result.blob)
			audioElement = new Audio(currentAudioUrl)

			// 监听事件
			audioElement.onplay = () => {
				status.value = 'playing'
				isPlaying.value = true
				isLoading.value = false
				onPlayStart?.()
				startAudioWatchdog()
				logger.info('TTS playback started')
			}

			audioElement.onended = () => {
				clearAudioWatchdog()
				status.value = 'idle'
				isPlaying.value = false
				onPlayEnd?.()
				cleanup()
				logger.info('TTS playback ended')
			}

			audioElement.onpause = () => {
				if (status.value === 'playing') {
					status.value = 'paused'
					isPlaying.value = false
					onPause?.()
					logger.info('TTS playback paused')
				}
			}

			audioElement.onerror = error => {
				clearAudioWatchdog()
				logger.error('TTS playback error', error)
				status.value = 'error'
				isPlaying.value = false
				isLoading.value = false

				const ttsError: TTSError = {
					code: 'TTS_PLAYBACK_ERROR',
					message: 'Failed to play audio',
					details: error
				}
				onError?.(ttsError)
				cleanup()
			}

			// 开始播放
			await audioElement.play()
		} catch (error) {
			logger.error('TTS play failed', error)

			clearAudioWatchdog()
			clearNativeWatchdog()
			usingNativeTTS = false
			status.value = 'error'
			isPlaying.value = false
			isLoading.value = false

			const ttsError: TTSError = {
				code: 'TTS_PLAY_ERROR',
				message: error instanceof Error ? error.message : 'Failed to play TTS',
				details: error
			}

			onError?.(ttsError)
			cleanup()
		}
	}

	/**
	 * 暂停播放
	 */
	function pause(): void {
		if (audioElement && !audioElement.paused) {
			audioElement.pause()
			logger.info('TTS playback paused')
		}
	}

	/**
	 * 恢复播放
	 */
	async function resume(): Promise<void> {
		if (audioElement && audioElement.paused && status.value === 'paused') {
			try {
				await audioElement.play()
				status.value = 'playing'
				isPlaying.value = true
				onResume?.()
				logger.info('TTS playback resumed')
			} catch (error) {
				logger.error('TTS resume failed', error)
				const ttsError: TTSError = {
					code: 'TTS_RESUME_ERROR',
					message: 'Failed to resume playback',
					details: error
				}
				onError?.(ttsError)
			}
		}
	}

	/**
	 * 停止播放
	 */
	function stop(): void {
		clearAudioWatchdog()
		clearNativeWatchdog()
		if (audioElement) {
			audioElement.pause()
			audioElement.currentTime = 0
		}
		if (usingNativeTTS) {
			NativeTTS.stop()
			usingNativeTTS = false
		}
		cleanup()
		status.value = 'idle'
		isPlaying.value = false
		isLoading.value = false
		logger.info('TTS playback stopped')
	}

	/**
	 * 清理资源
	 */
	function cleanup(): void {
		if (audioElement) {
			audioElement.onplay = null
			audioElement.onended = null
			audioElement.onpause = null
			audioElement.onerror = null
			audioElement = null
		}

		if (currentAudioUrl) {
			URL.revokeObjectURL(currentAudioUrl)
			currentAudioUrl = null
		}
	}

	return {
		// 状态
		status,
		isPlaying,
		isLoading,

		// 方法
		play,
		pause,
		resume,
		stop
	}
}

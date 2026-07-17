/**
 * TTS (Text-to-Speech) 服务
 * 基于火山引擎 TTS API
 */

import { Capacitor, CapacitorHttp } from '@capacitor/core'
import { Network } from '@capacitor/network'
import { getToken } from '@dintal/auth'
import { createLogger, resetAllStores } from '@dintal/common'
import { httpInstance } from '../../http/instance'
import type { TTSConfig, TTSError, TTSSynthesizeRequest, TTSSynthesizeResult } from './types'
import { AudioFormatEnum, VoiceTypeEnum } from './types'

const logger = createLogger('TTSService')

const CLOUD_TTS_TIMEOUT = 8000

let cachedOffline: boolean | null = null

if (typeof Capacitor !== 'undefined' && Capacitor.isNativePlatform()) {
	Network.getStatus().then(s => { cachedOffline = !s.connected }).catch(() => {})
	Network.addListener('networkStatusChange', (s) => {
		cachedOffline = !s.connected
	})
}

async function isOffline(): Promise<boolean> {
	if (!Capacitor.isNativePlatform()) return false
	if (cachedOffline !== null) return cachedOffline
	try {
		const status = await Promise.race([
			Network.getStatus(),
			new Promise<never>((_, reject) => setTimeout(() => reject(new Error('Network check timeout')), 3000))
		])
		cachedOffline = !status.connected
		return cachedOffline
	} catch {
		return false
	}
}

/**
 * 默认配置
 */
const defaultConfig: TTSConfig = {
	apiBaseUrl: '', // 使用空字符串,让 httpInstance 使用默认的 baseURL
	defaultVoiceType: VoiceTypeEnum.ZH_FEMALE_CANCAN,
	defaultAudioFormat: AudioFormatEnum.MP3,
	defaultSpeedRatio: 1.0,
	defaultVolumeRatio: 1.0
}

function isCapacitorNativeHttp(): boolean {
	return typeof Capacitor !== 'undefined' && Capacitor.isNativePlatform()
}

function ttsAbsoluteUrl(): string {
	const base = (import.meta.env.VITE_API_BASE_URL || '').replace(/\/$/, '')
	return `${base}/asr-server/api/tts`
}

function buildTtsHeaders(): Record<string, string> {
	const headers: Record<string, string> = {
		'Content-Type': 'application/json',
		scope: import.meta.env.VITE_KEYCLOAK_REALM || 'jhipster',
		token_type: 'Bearer'
	}
	const token = getToken()
	if (token) {
		headers.Authorization = `Bearer ${token}`
	}
	return headers
}

/**
 * CapacitorHttp 原生请求在 responseType arraybuffer 下将 body 以 base64 传回 JS
 */
function capacitorBinaryResponseToArrayBuffer(data: unknown): ArrayBuffer {
	if (data instanceof ArrayBuffer) {
		return data
	}
	if (ArrayBuffer.isView(data)) {
		const view = data as ArrayBufferView
		const copy = new Uint8Array(view.byteLength)
		copy.set(new Uint8Array(view.buffer, view.byteOffset, view.byteLength))
		return copy.buffer
	}
	if (typeof data !== 'string') {
		throw new Error(`Unexpected TTS response data type: ${typeof data}`)
	}
	try {
		const binary = atob(data)
		const len = binary.length
		const bytes = new Uint8Array(len)
		for (let i = 0; i < len; i++) {
			bytes[i] = binary.charCodeAt(i)
		}
		return bytes.buffer
	} catch {
		// 非 base64（不应出现在原生 CapacitorHttp；兜底按字节序列处理）
		const len = data.length
		const bytes = new Uint8Array(len)
		for (let i = 0; i < len; i++) {
			bytes[i] = data.charCodeAt(i) & 0xff
		}
		return bytes.buffer
	}
}

function headerContentType(headers: Record<string, string>): string | undefined {
	const key = Object.keys(headers).find(k => k.toLowerCase() === 'content-type')
	return key ? headers[key] : undefined
}

/**
 * TTS 服务类
 */
export class TTSService {
	private config: TTSConfig

	constructor(config?: Partial<TTSConfig>) {
		this.config = { ...defaultConfig, ...config }
	}

	/**
	 * 合成语音
	 *
	 * 仅做"用云端还是原生"的决策，不直接驱动原生 speak —— 原生分支只返回
	 * { type: 'native', ... } 信号，由 player 在标记 usingNativeTTS 之后再调用
	 * NativeTTS.speak，从而消除 speak 完成/出错事件早于状态标记到达的竞态。
	 * @param request 合成请求参数
	 * @returns 云端音频 Blob 或原生降级信号
	 */
	async synthesize(request: TTSSynthesizeRequest): Promise<TTSSynthesizeResult> {
		const {
			text,
			voiceType = this.config.defaultVoiceType,
			audioFormat = this.config.defaultAudioFormat,
			speedRatio = this.config.defaultSpeedRatio,
			volumeRatio = this.config.defaultVolumeRatio,
			pitchRatio
		} = request

		if (!text || text.trim().length === 0) {
			throw new Error('Text is required')
		}

		if (await isOffline()) {
			logger.info('Offline detected, using native TTS')
			return { type: 'native', text, language: 'zh-CN', rate: speedRatio ?? 1.0 }
		}

		logger.info('TTS synthesizing', {
			text: text.substring(0, 50),
			voiceType,
			audioFormat
		})

		try {
			const blob = await this._cloudSynthesize(text, voiceType, audioFormat, speedRatio, volumeRatio, pitchRatio)
			return { type: 'cloud', blob }
		} catch (error) {
			logger.warn('Cloud TTS failed, falling back to native', error)
			if (Capacitor.isNativePlatform()) {
				return { type: 'native', text, language: 'zh-CN', rate: speedRatio ?? 1.0 }
			}
			throw this._handleError(error)
		}
	}

	/**
	 * 云端 TTS 合成（带超时）
	 */
	private async _cloudSynthesize(
		text: string,
		voiceType?: string,
		audioFormat?: string,
		speedRatio?: number,
		volumeRatio?: number,
		pitchRatio?: number
	): Promise<Blob> {
		const timeoutPromise = new Promise<never>((_, reject) => {
			setTimeout(() => reject(new Error('Cloud TTS timeout')), CLOUD_TTS_TIMEOUT)
		})

		const synthesizePromise = this._doCloudRequest(text, voiceType, audioFormat, speedRatio, volumeRatio, pitchRatio)
		return Promise.race([synthesizePromise, timeoutPromise])
	}

	/**
	 * 执行云端 TTS 请求
	 */
	private async _doCloudRequest(
		text: string,
		voiceType?: string,
		audioFormat?: string,
		speedRatio?: number,
		volumeRatio?: number,
		pitchRatio?: number
	): Promise<Blob> {
		if (isCapacitorNativeHttp()) {
			const httpResponse = await CapacitorHttp.post({
				url: ttsAbsoluteUrl(),
				headers: buildTtsHeaders(),
				data: {
					text,
					voice_type: voiceType,
					audio_format: audioFormat,
					speed_ratio: speedRatio,
					volume_ratio: volumeRatio,
					pitch_ratio: pitchRatio
				},
				responseType: 'arraybuffer',
				connectTimeout: 8000,
				readTimeout: 30000
			})

			if (httpResponse.status === 401) {
				logger.warn('TTS CapacitorHttp 401 Unauthorized, resetting stores and reloading')
				try {
					resetAllStores()
				} catch (e) {
					logger.error('Failed to reset stores on 401', e)
				}
				window.location.reload()
				throw new Error('TTS API unauthorized')
			}

			if (httpResponse.status !== 200) {
				throw new Error(`TTS API failed: ${httpResponse.status}`)
			}

			const mime =
				headerContentType(httpResponse.headers)?.split(';')[0]?.trim() || 'audio/mpeg'
			const buf = capacitorBinaryResponseToArrayBuffer(httpResponse.data)
			const audioBlob = new Blob([buf], { type: mime })
			logger.info('TTS synthesis successful (CapacitorHttp)', {
				size: audioBlob.size,
				type: audioBlob.type
			})
			return audioBlob
		}

		const response = await httpInstance.post(
			'/asr-server/api/tts',
			{
				text,
				voice_type: voiceType,
				audio_format: audioFormat,
				speed_ratio: speedRatio,
				volume_ratio: volumeRatio,
				pitch_ratio: pitchRatio
			},
			{
				responseType: 'arraybuffer'
			}
		)

		if (response.status !== 200) {
			throw new Error(`TTS API failed: ${response.status}`)
		}

		const audioBlob = this._toBlob(
			response.data,
			(response.headers?.['content-type'] as string | undefined) || undefined
		)
		logger.info('TTS synthesis successful', {
			size: audioBlob.size,
			type: audioBlob.type
		})

		return audioBlob
	}

	/**
	 * 将响应数据转换为 Blob（Web / Electron 下 axios 返回）
	 */
	private _toBlob(data: unknown, contentType?: string): Blob {
		const mimeType = contentType?.split(';')[0]?.trim() || 'audio/mpeg'

		if (data instanceof Blob) {
			return data
		}

		if (data instanceof ArrayBuffer) {
			return new Blob([data], { type: mimeType })
		}

		if (ArrayBuffer.isView(data)) {
			return new Blob([data.buffer as ArrayBuffer], { type: mimeType })
		}

		throw new Error(`Unexpected TTS response data type: ${typeof data}`)
	}

	/**
	 * 合成语音并返回 URL
	 *
	 * 注意：原生降级分支不会在此处播放，返回 null。需要原生播放的调用方
	 * 请直接使用 synthesize() 拿到 { type: 'native' } 信号自行驱动 NativeTTS。
	 * @param request 合成请求参数
	 * @returns 云端音频 Blob URL，原生降级时返回 null
	 */
	async synthesizeToUrl(request: TTSSynthesizeRequest): Promise<string | null> {
		const result = await this.synthesize(request)
		if (result.type === 'native') return null
		return URL.createObjectURL(result.blob)
	}

	/**
	 * 处理错误
	 */
	private _handleError(error: unknown): TTSError {
		if (error instanceof Error) {
			return {
				code: 'TTS_SYNTHESIS_ERROR',
				message: error.message,
				details: error
			}
		}

		return {
			code: 'TTS_UNKNOWN_ERROR',
			message: 'Unknown TTS error',
			details: error
		}
	}
}

/**
 * 创建 TTS 服务实例
 */
export function createTTSService(config?: Partial<TTSConfig>): TTSService {
	return new TTSService(config)
}

/**
 * 默认 TTS 服务实例
 */
export const ttsService = createTTSService()

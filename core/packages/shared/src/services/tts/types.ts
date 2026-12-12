/**
 * TTS (Text-to-Speech) 服务 - 类型定义
 * 基于火山引擎 TTS API
 */

/**
 * 音频格式枚举
 */
export const AudioFormatEnum = {
	MP3: 'mp3',
	WAV: 'wav',
	PCM: 'pcm',
	OGG_OPUS: 'ogg_opus'
} as const

export type AudioFormat = (typeof AudioFormatEnum)[keyof typeof AudioFormatEnum]

/**
 * 语音人类型枚举 - 大模型音色
 */
export const VoiceTypeEnum = {
	// 中文大模型音色
	ZH_FEMALE_CANCAN: 'zh_female_cancan_mars_bigtts', // 灿灿
	ZH_MALE_QINGSE: 'zh_male_qingse_mars_bigtts', // 清澈男声
	ZH_FEMALE_YANGGUANG: 'zh_female_yangguang_mars_bigtts', // 阳光女声

	// 英文大模型音色
	EN_FEMALE_AMANDA: 'en_female_amanda_mars_bigtts',
	EN_MALE_ADAM: 'en_male_adam_mars_bigtts'
} as const

export type VoiceType = (typeof VoiceTypeEnum)[keyof typeof VoiceTypeEnum]

/**
 * TTS 合成请求参数
 */
export interface TTSSynthesizeRequest {
	/** 要合成的文本 */
	text: string
	/** 语音人类型 (默认: zh_female_cancan_mars_bigtts) */
	voiceType?: VoiceType
	/** 音频格式 (默认: mp3) */
	audioFormat?: AudioFormat
	/** 语速比例 0.5-2.0 (默认: 1.0) */
	speedRatio?: number
	/** 音量比例 0.5-2.0 (默认: 1.0) */
	volumeRatio?: number
	/** 音调比例 0.5-2.0 (默认: 1.0) */
	pitchRatio?: number
}

/**
 * TTS 配置
 */
export interface TTSConfig {
	/** TTS API 基础 URL */
	apiBaseUrl: string
	/** 默认语音人类型 */
	defaultVoiceType?: VoiceType
	/** 默认音频格式 */
	defaultAudioFormat?: AudioFormat
	/** 默认语速 */
	defaultSpeedRatio?: number
	/** 默认音量 */
	defaultVolumeRatio?: number
}

/**
 * 云端合成结果：返回可直接播放的音频 Blob
 */
export interface TTSCloudPlayback {
	type: 'cloud'
	blob: Blob
}

/**
 * 原生引擎降级结果：仅作"决策"信号，实际 speak 调用由 player 负责
 * （这样 player 能在调用 NativeTTS.speak 之前先标记 usingNativeTTS，消除事件竞态）
 */
export interface TTSNativePlayback {
	type: 'native'
	text: string
	language: string
	rate: number
}

export type TTSSynthesizeResult = TTSCloudPlayback | TTSNativePlayback

/**
 * TTS 播放状态
 */
export type TTSPlayStatus = 'idle' | 'loading' | 'playing' | 'paused' | 'error'

/**
 * TTS 错误
 */
export interface TTSError {
	code: string
	message: string
	details?: unknown
}

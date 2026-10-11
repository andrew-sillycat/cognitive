import { getToken } from '@dintal/auth'
import { createLogger } from '@dintal/common'
import axios from 'axios'
import type { SpeakerVerificationResult, VerifySpeakerOptions } from './types'

const logger = createLogger('SpeakerRecognitionService')

const DEFAULT_SPEAKER_RECOGNITION_BASE_URL = 'https://speaker.dev2.aquaintelling.com/api/v1'
const SPEAKER_VERIFICATION_PATH = '/verification/verify'
const DEFAULT_WAKEUP_AUDIO_FILE_NAME = 'wakeup_audio.wav'

interface SpeakerRecognitionApiResponse<T> {
	code: number
	message: string
	data: T
}

function getSpeakerRecognitionBaseUrl() {
	const configuredUrl = import.meta.env.VITE_SPEAKER_RECOGNITION_API_BASE_URL
	if (typeof configuredUrl === 'string' && configuredUrl.trim()) {
		return configuredUrl.trim().replace(/\/$/, '')
	}

	return DEFAULT_SPEAKER_RECOGNITION_BASE_URL
}

export async function verifySpeaker(options: VerifySpeakerOptions): Promise<SpeakerVerificationResult> {
	const formData = new FormData()
	formData.append('user_id', options.userId)
	formData.append('file', options.file, options.fileName || DEFAULT_WAKEUP_AUDIO_FILE_NAME)

	const url = `${getSpeakerRecognitionBaseUrl()}${SPEAKER_VERIFICATION_PATH}`
	logger.info('开始声纹 1:1 验证', {
		userId: options.userId,
		audioBytes: options.file.size,
	})

	const token = getToken()
	const response = await axios.post<SpeakerRecognitionApiResponse<SpeakerVerificationResult>>(url, formData, {
		headers: token ? { Authorization: `Bearer ${token}` } : undefined,
		timeout: 30_000,
	})
	const result = response.data.data

	logger.info('声纹 1:1 验证完成', {
		userId: result.user_id,
		matched: result.matched,
		score: result.score,
		threshold: result.threshold,
	})

	return result
}

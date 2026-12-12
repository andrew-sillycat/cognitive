import { getToken } from '@dintal/auth'
import { createLogger, uuid } from '@dintal/common'
import type { ASRError, ASRResponse } from './types'
import { normalizeASRMessage } from './useASRWebSocket'

const logger = createLogger('ASRTextQuerySSE')
const ASR_TEXT_QUERY_PATH = '/de-orchr/v1/text/query/stream'

export interface ASRTextQuerySSEOptions {
	url?: string
	sessionId?: string
	requestId?: string
	onMessage?: (data: ASRResponse) => void
	onOpen?: () => void
	onClose?: () => void
	onError?: (error: ASRError) => void
}

export interface ASRTextQuerySSEHandle {
	sendText: (text: string, options?: Pick<ASRTextQuerySSEOptions, 'sessionId' | 'requestId'>) => string | null
	abort: () => void
}

function resolveTextQueryUrl(url?: string) {
	if (url) return url

	const baseUrl = import.meta.env.VITE_API_BASE_URL
	if (!baseUrl) {
		logger.error('VITE_API_BASE_URL is not defined in environment variables')
		throw new Error('VITE_API_BASE_URL is not defined')
	}

	return `${baseUrl.replace(/\/$/, '')}${ASR_TEXT_QUERY_PATH}?Authorization=${encodeURIComponent('Bearer ' + getToken())}`
}

function createHeaders() {
	const headers: Record<string, string> = {
		Accept: 'text/event-stream',
		'Content-Type': 'application/json; charset=utf-8',
		scope: import.meta.env.VITE_KEYCLOAK_REALM || 'jhipster',
		token_type: 'Bearer',
	}

	const token = getToken()
	if (token) {
		headers.Authorization = `Bearer ${token}`
	}

	return headers
}

function parseSSEBlock(eventName: string | null, dataLines: string[]) {
	if (!dataLines.length) return null

	const data = dataLines.join('\n')
	try {
		const payload = JSON.parse(data) as ASRResponse
		if (eventName && !payload.event) {
			payload.event = eventName
		}
		return payload
	} catch {
		return {
			event: eventName || 'message',
			text: data,
		} satisfies ASRResponse
	}
}

function dispatchSSEBlock(
	block: string,
	onPayload: (payload: ASRResponse) => void,
) {
	let eventName: string | null = null
	const dataLines: string[] = []

	for (const rawLine of block.split(/\r?\n/)) {
		if (rawLine.startsWith('event:')) {
			eventName = rawLine.slice('event:'.length).trim()
		} else if (rawLine.startsWith('data:')) {
			dataLines.push(rawLine.slice('data:'.length).trimStart())
		}
	}

	const payload = parseSSEBlock(eventName, dataLines)
	if (payload) {
		onPayload(normalizeASRMessage(payload))
	}
}

export function useASRTextQuerySSE(options: ASRTextQuerySSEOptions = {}): ASRTextQuerySSEHandle {
	let controller: AbortController | null = null

	function abort() {
		controller?.abort()
		controller = null
	}

	function sendText(
		text: string,
		sendOptions: Pick<ASRTextQuerySSEOptions, 'sessionId' | 'requestId'> = {},
	) {
		const query = text.trim()
		if (!query) {
			logger.warn('Text query is empty, skipping')
			return null
		}

		abort()

		const requestId = sendOptions.requestId || options.requestId || uuid()
		const payload: Record<string, string> = {
			query,
			request_id: requestId,
		}
		const sessionId = sendOptions.sessionId || options.sessionId
		if (sessionId) {
			payload.session_id = sessionId
		}

		const activeController = new AbortController()
		controller = activeController

		void (async () => {
			try {
				options.onOpen?.()

				const response = await fetch(resolveTextQueryUrl(options.url), {
					method: 'POST',
					headers: createHeaders(),
					body: JSON.stringify(payload),
					signal: activeController.signal,
				})

				if (!response.ok) {
					throw new Error(`HTTP error! status: ${response.status}`)
				}

				const reader = response.body?.getReader()
				if (!reader) {
					throw new Error('Response body is not readable')
				}

				const decoder = new TextDecoder()
				let buffer = ''

				while (true) {
					const { done, value } = await reader.read()
					if (done) break

					buffer += decoder.decode(value, { stream: true })
					const blocks = buffer.split(/\r?\n\r?\n/)
					buffer = blocks.pop() || ''

					for (const block of blocks) {
						dispatchSSEBlock(block, payload => options.onMessage?.(payload))
					}
				}

				if (buffer.trim()) {
					dispatchSSEBlock(buffer, payload => options.onMessage?.(payload))
				}

				options.onClose?.()
			} catch (error) {
				if (error instanceof Error && error.name === 'AbortError') {
					logger.info('Text query SSE aborted')
					options.onClose?.()
					return
				}

				logger.error('Text query SSE failed', error)
				options.onError?.({
					code: 'SSE_ERROR',
					message: error instanceof Error ? error.message : 'SSE 连接错误',
					details: error,
				})
				options.onClose?.()
			} finally {
				if (controller === activeController) {
					controller = null
				}
			}
		})()

		return requestId
	}

	return {
		sendText,
		abort,
	}
}

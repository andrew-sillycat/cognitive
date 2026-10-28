import { beforeEach, describe, expect, it, vi } from 'vitest'

const { getTokenMock, postMock } = vi.hoisted(() => ({
	getTokenMock: vi.fn<() => string | null>(),
	postMock: vi.fn(),
}))

vi.mock('@dintal/common', async () => {
	const actual = await vi.importActual<typeof import('@dintal/common')>('@dintal/common')

	return {
		...actual,
		createLogger: () => ({ debug: vi.fn(), info: vi.fn(), warn: vi.fn(), error: vi.fn() }),
	}
})

vi.mock('@dintal/auth', () => ({
	getToken: getTokenMock,
}))

vi.mock('axios', () => ({
	default: {
		post: postMock,
	},
}))

import { verifySpeaker } from './service'

describe('verifySpeaker', () => {
	beforeEach(() => {
		getTokenMock.mockReset()
		postMock.mockReset()
		vi.unstubAllEnvs()
	})

	it('sends bearer token with verification request and unwraps API response data', async () => {
		getTokenMock.mockReturnValue('token-1')
		postMock.mockResolvedValue({
			data: {
				code: 200,
				message: 'OK',
				data: {
					user_id: 'user-1',
					speaker_name: 'speaker-1',
					matched: true,
					score: 0.9,
					threshold: 0.8,
				},
			},
		})

		const result = await verifySpeaker({
			userId: 'user-1',
			file: new Blob(['audio']),
		})

		expect(postMock).toHaveBeenCalledWith(
			'https://speaker.dev2.aquaintelling.com/api/v1/verification/verify',
			expect.any(FormData),
			{
				headers: {
					Authorization: 'Bearer token-1',
				},
				timeout: 30_000,
			}
		)
		expect(result).toEqual({
			user_id: 'user-1',
			speaker_name: 'speaker-1',
			matched: true,
			score: 0.9,
			threshold: 0.8,
		})
	})
})

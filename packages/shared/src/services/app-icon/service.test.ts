import { beforeEach, describe, expect, it, vi } from 'vitest'

const setIconMock = vi.fn<(options: { icon: string }) => Promise<void>>()
const getAdapterPlatformMock = vi.fn<() => 'capacitor' | 'electron' | 'web'>()

vi.mock('@dintal/platform', () => ({
	getAdapterPlatform: getAdapterPlatformMock,
}))

vi.mock('app-icon', () => ({
	AppIcon: {
		setIcon: setIconMock,
	},
}))

describe('AppIconService', () => {
	beforeEach(() => {
		vi.resetModules()
		vi.clearAllMocks()
		getAdapterPlatformMock.mockReturnValue('web')

		Object.defineProperty(globalThis, 'window', {
			value: undefined,
			configurable: true,
			writable: true,
		})
	})

	it('applies employee_a icon on Android capacitor', async () => {
		getAdapterPlatformMock.mockReturnValue('capacitor')
		Object.defineProperty(globalThis, 'window', {
			value: {
				Capacitor: {
					isNativePlatform: () => true,
					getPlatform: () => 'android',
				},
			},
			configurable: true,
			writable: true,
		})

		const { appIconService } = await import('./service')

		await appIconService.syncIconFromEmployeeMeta({ icon: 'employee_a' })

		expect(setIconMock).toHaveBeenCalledWith({ icon: 'employee_a' })
	})

	it('falls back to default icon for unknown metadata value', async () => {
		getAdapterPlatformMock.mockReturnValue('capacitor')
		Object.defineProperty(globalThis, 'window', {
			value: {
				Capacitor: {
					isNativePlatform: () => true,
					getPlatform: () => 'android',
				},
			},
			configurable: true,
			writable: true,
		})

		const { appIconService } = await import('./service')

		await appIconService.syncIconFromEmployeeMeta({ icon: 'unexpected' })

		expect(setIconMock).toHaveBeenCalledWith({ icon: 'default' })
	})

	it('is a no-op on non-Android platforms', async () => {
		getAdapterPlatformMock.mockReturnValue('web')

		const { appIconService } = await import('./service')

		await appIconService.syncIconFromEmployeeMeta({ icon: 'employee_a' })

		expect(setIconMock).not.toHaveBeenCalled()
	})
})

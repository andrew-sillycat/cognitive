import { getAdapterPlatform } from '@dintal/platform'
import { AppIcon } from 'app-icon'

import { AppIconValue } from './constants'

export interface EmployeeMetaOptions {
	stageIcon?: string
	icon?: string
}

export class AppIconService {
	private static instance: AppIconService | null = null

	static getInstance(): AppIconService {
		if (!AppIconService.instance) {
			AppIconService.instance = new AppIconService()
		}

		return AppIconService.instance
	}

	async syncIconFromEmployeeMeta(options?: EmployeeMetaOptions): Promise<void> {
		if (!this.isAndroidCapacitor()) {
			return
		}

		const targetIcon = this.normalizeIcon(options?.stageIcon || options?.icon)
		// console.log('AppIcon targetIcon =', targetIcon, options)
		await AppIcon.setIcon({ icon: targetIcon })
	}

	private normalizeIcon(icon?: string) {
		return icon === AppIconValue.EmployeeA
			? AppIconValue.EmployeeA
			: AppIconValue.Default
	}

	private isAndroidCapacitor(): boolean {
		if (getAdapterPlatform() !== 'capacitor') {
			return false
		}

		const capacitor = (globalThis as typeof globalThis & {
			window?: {
				Capacitor?: {
					isNativePlatform?: () => boolean
					getPlatform?: () => string
				}
			}
		}).window?.Capacitor

		return Boolean(
			capacitor?.isNativePlatform?.() && capacitor.getPlatform?.() === 'android',
		)
	}
}

export const appIconService = AppIconService.getInstance()

import { defineStore } from 'pinia'

export const useDeviceAliasStore = defineStore('bluetooth-device-aliases', {
	state: () => ({
		aliases: {} as Record<string, string>
	}),
	actions: {
		setAlias(deviceId: string, alias: string) {
			if (!alias) {
				delete this.aliases[deviceId]
			} else {
				this.aliases[deviceId] = alias
			}
		},
		getAlias(deviceId: string): string | undefined {
			return this.aliases[deviceId]
		}
	},
	asyncPersist: {
		key: 'bluetooth-device-aliases',
		pick: ['aliases']
	}
})

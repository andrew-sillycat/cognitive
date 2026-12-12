export const AppIconValue = {
	Default: 'default',
	EmployeeA: 'employee_a',
} as const

export type AppIconValue =
	(typeof AppIconValue)[keyof typeof AppIconValue]

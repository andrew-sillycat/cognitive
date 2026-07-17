export interface SpeakerVerificationResult {
	user_id: string
	speaker_name: string
	matched: boolean
	score: number
	threshold: number
}

export interface VerifySpeakerOptions {
	userId: string
	file: Blob
	fileName?: string
}

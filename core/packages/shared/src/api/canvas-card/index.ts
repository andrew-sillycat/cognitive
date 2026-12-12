/**
 * Canvas Card API 模块
 *
 * 功能:
 * - 批量获取 Canvas Card 资源
 */

import { httpInstance } from '../../http/instance'
import type { BatchGetCanvasCardsResponse } from './types'

/**
 * 批量获取 Canvas Card 资源
 *
 * @param canvas_ids - Canvas ID 列表
 * @returns Canvas Card 资源数据
 *
 * @example
 * ```ts
 * const response = await canvasCardApi.batchGetCanvasCards(['card-id-1', 'card-id-2'])
 * const firstCard = response.data.items[0]
 * if (firstCard.exists) {
 *   console.log(firstCard.manifest, firstCard.resources)
 * }
 * ```
 */
export function batchGetCanvasCards(canvas_ids: string[]) {
	return httpInstance.post<BatchGetCanvasCardsResponse>(
		'/space-api/static/canvas/bundle/batch',
		{ canvas_ids }
	)
}

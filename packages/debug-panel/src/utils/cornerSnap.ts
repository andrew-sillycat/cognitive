import type { Position } from '../types'

/**
 * 安全区域接口
 */
export interface SafeAreaInsets {
  top: number
  right: number
  bottom: number
  left: number
}

/**
 * 四角吸附算法 (支持安全区域)
 * 计算当前位置最接近的屏幕四角，并返回吸附后的位置
 *
 * @param x 当前 X 坐标
 * @param y 当前 Y 坐标
 * @param buttonSize 按钮尺寸（默认 56px）
 * @param margin 距离边缘的基础边距（默认 20px）
 * @param safeArea 安全区域边距（可选,用于避开刘海/圆角/手势条）
 * @returns 吸附后的位置坐标
 */
export function snapToCorner(
  x: number,
  y: number,
  buttonSize = 56,
  margin = 20,
  safeArea?: SafeAreaInsets
): Position {
  const viewportWidth = window.innerWidth
  const viewportHeight = window.innerHeight

  // 计算实际边距 (基础边距 + 安全区域)
  const topMargin = margin + (safeArea?.top || 0)
  const rightMargin = margin + (safeArea?.right || 0)
  const bottomMargin = margin + (safeArea?.bottom || 0)
  const leftMargin = margin + (safeArea?.left || 0)

  // 定义四个角的坐标 (考虑安全区域)
  const corners: Position[] = [
    { x: leftMargin, y: topMargin }, // 左上
    { x: viewportWidth - buttonSize - rightMargin, y: topMargin }, // 右上
    { x: leftMargin, y: viewportHeight - buttonSize - bottomMargin }, // 左下
    {
      x: viewportWidth - buttonSize - rightMargin,
      y: viewportHeight - buttonSize - bottomMargin
    } // 右下
  ]

  // 计算到各个角的距离，找出最近的角
  let minDistance = Number.POSITIVE_INFINITY
  let targetCorner: Position = corners[0]!

  for (const corner of corners) {
    const distance = Math.sqrt((x - corner.x) ** 2 + (y - corner.y) ** 2)
    if (distance < minDistance) {
      minDistance = distance
      targetCorner = corner
    }
  }

  return targetCorner
}

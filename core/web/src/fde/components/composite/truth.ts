import { validFen } from './lossless'

export type Source = 'registry' | 'report'
export type Strategy = 'priority_with_check' | 'conservative_max' | 'exact_consensus'
export type Candidate = { source: string; currency: string; amount_fen: string; raw_text?: string }
type Decision = {
  reason: string
  deviation?: string
  chosen?: Candidate
  comparison?: 'equal' | 'within_tolerance' | 'lower'
}

const abs = (n: bigint) => n < 0n ? -n : n

function percentLabel(diff: bigint, denominator: bigint): string {
  if (!diff) return '0%'
  const scaled = diff * 10000n
  const hundredths = scaled / denominator
  const approximate = scaled % denominator > 0n
  if (!hundredths) return '< 0.01%'
  const digits = String(hundredths % 100n).padStart(2, '0').replace(/0+$/, '')
  return (approximate ? '≈ ' : '') + String(hundredths / 100n) + (digits ? '.' + digits : '') + '%'
}

// Client-only illustration of ResolveCompositeTruth for these two named sources.
// Compare exact ratios before formatting any value for display.
export function compareMoney(
  rows: Record<Source, Candidate>, priority: Source, strategy: Strategy, percent: string
): Decision {
  const first = rows[priority]
  const other = rows[priority === 'registry' ? 'report' : 'registry']
  for (const entry of [first, other]) {
    if (!/^[A-Z]{3}$/.test(entry.currency)) return { reason: entry.source + ' 缺少有效币种。请填写三个大写英文字母。' }
    if (!validFen(entry.amount_fen)) return { reason: entry.source + ' 金额无效。请填写 64 位有符号整数分值。' }
  }
  if (first.currency !== other.currency) return { reason: '币种冲突。请核对来源，不自动换汇。' }

  const exact = strategy === 'exact_consensus'
  const maximum = strategy === 'conservative_max'
  const skipThreshold = maximum && percent === ''
  const threshold = exact || skipThreshold ? '0' : percent
  if (!/^\d+(\.\d+)?$/.test(threshold)) return { reason: '容差须为 0 到 100 的百分数。' }
  const scale = 100n * 10n ** BigInt(threshold.split('.')[1]?.length ?? 0)
  const limit = BigInt(threshold.replace('.', ''))
  if (limit > scale) return { reason: '容差不能超过 100%。' }

  const a = BigInt(first.amount_fen)
  const b = BigInt(other.amount_fen)
  const diff = abs(a - b)
  const denominator = abs(a) > abs(b) ? abs(a) : abs(b)
  const deviation = percentLabel(diff, denominator)
  if (a === b) return { chosen: first, deviation, comparison: 'equal', reason: '两份金额与币种一致。按权威顺位保留第一来源的完整值。' }
  if (exact) return { deviation, reason: '金额不同。完全一致策略要求币种和分值都相同。' }
  if (!skipThreshold && diff * scale > limit * denominator) {
    return { deviation, reason: '偏差超过容差 ' + threshold + '%，请复核两份来源。' }
  }
  const chosen = maximum && b > a ? other : first
  const boundary = diff * scale === limit * denominator
  const check = skipThreshold ? '未设置容差。' : (boundary ? '偏差等于容差，允许采信。' : '偏差在容差内。')
  return {
    chosen, deviation, comparison: skipThreshold ? 'lower' : 'within_tolerance',
    reason: check + (maximum ? '按审慎取高策略选择较高金额。' : '按权威顺位选择第一来源。')
  }
}

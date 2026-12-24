import assert from 'node:assert/strict'
import { describe, it } from 'node:test'

import { parseExactJson, stringifyExact, validFen } from '../lossless'
import { configError, fieldMap, initial, locallyAssemble } from '../money'

describe('lossless int64 money_fen primitives (INV-05)', () => {
  it('validates signed 64-bit integer boundaries without float64 rounding', () => {
    assert.equal(validFen('0'), true)
    assert.equal(validFen('9007199254740993'), true)
    assert.equal(validFen('9223372036854775807'), true)
    assert.equal(validFen('-9223372036854775808'), true)

    assert.equal(validFen('9223372036854775808'), false)
    assert.equal(validFen('-9223372036854775809'), false)
    assert.equal(validFen('01'), false)
    assert.equal(validFen('3150.50'), false)
    assert.equal(validFen('1e6'), false)
    assert.equal(validFen(''), false)
  })

  it('parses and stringifies >53-bit JSON amounts as exact BigInt', () => {
    const parsed = parseExactJson('{"currency":"CNY","amount_fen":9007199254740993,"active":true}') as Record<string, unknown>
    assert.equal(parsed.currency, 'CNY')
    assert.equal(parsed.amount_fen, 9007199254740993n)
    assert.equal(parsed.active, true)
    assert.equal(
      stringifyExact(parsed),
      '{"currency":"CNY","amount_fen":9007199254740993,"active":true}',
    )
  })

  it('rejects duplicate JSON keys, floats, excessive nesting, and unsafe JS numbers', () => {
    assert.throws(() => parseExactJson('{"amount_fen":100,"amount_fen":200}'), /字段重复/)
    assert.throws(() => parseExactJson('{"amount_fen":12.34}'), /只接受整数/)
    assert.throws(() => parseExactJson('{"amount_fen":100} trailing'), /只接受整数/)
    assert.throws(() => parseExactJson('['.repeat(35) + ']'.repeat(35)), /嵌套层数过多/)
    assert.throws(() => stringifyExact(9007199254740992), /需要无损整数/)
  })
})

describe('composite Money assembly and binding validation (INV-01 / INV-05)', () => {
  it('maps and assembles parts and whole JSON modes accurately', () => {
    const parts = initial()
    assert.equal(configError(parts), '')
    assert.deepEqual(fieldMap(parts), {
      ccy: 'registered_capital.currency',
      amt: 'registered_capital.amount_fen',
      raw: 'registered_capital.raw_text',
    })

    const preview = locallyAssemble(parts, {
      ccy: 'CNY',
      amt: '9007199254740993',
      raw: '人民币玖仟零柒万余元',
    })
    assert.deepEqual(preview, {
      value: {
        currency: 'CNY',
        amount_fen: '9007199254740993',
        raw_text: '人民币玖仟零柒万余元',
      },
    })

    const whole = { ...initial(), mode: 'whole' as const, column: 'money_json' }
    const wholePreview = locallyAssemble(whole, {
      money_json: '{"currency":"USD","amount_fen":4500000000}',
    })
    assert.deepEqual(wholePreview, {
      value: { currency: 'USD', amount_fen: '4500000000' },
    })
  })

  it('rejects missing bindings, duplicate columns, unknown struct fields, and quoted whole integers', () => {
    assert.match(
      configError({ mode: 'parts', source: { currency: 'c', amount_fen: 'c', raw_text: '' }, column: '' }),
      /同一来源列只能绑定一个字段/,
    )
    assert.match(
      configError({ mode: 'parts', source: { currency: '', amount_fen: 'amt', raw_text: '' }, column: '' }),
      /币种和金额都必须绑定/,
    )

    const badCurrency = locallyAssemble(initial(), { ccy: 'rmb', amt: '100', raw: '' })
    assert.equal(badCurrency.issue?.path, 'registered_capital.currency')

    const quotedWhole = locallyAssemble(
      { ...initial(), mode: 'whole', column: 'money_json' },
      { money_json: '{"currency":"CNY","amount_fen":"100"}' },
    )
    assert.equal(quotedWhole.issue?.path, 'registered_capital.amount_fen')

    const extraField = locallyAssemble(
      { ...initial(), mode: 'whole', column: 'money_json' },
      { money_json: '{"currency":"CNY","amount_fen":100,"unexpected":1}' },
    )
    assert.equal(extraField.issue?.code, 'STRUCT_UNKNOWN')
  })
})

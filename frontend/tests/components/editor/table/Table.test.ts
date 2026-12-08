import { describe, expect, it } from 'vitest'
import { deleteColumn, insertRow, serializeTable, sortByColumn } from '@/components/editor/table/Table'

const table = {
  header: ['name', 'qty'],
  align: [null, 'right' as const],
  rows: [
    ['pear', '2'],
    ['apple', '5'],
  ],
}

describe('table', () => {
  it('writes markdown with its alignment and escaped pipes', () => {
    expect(serializeTable({ ...table, rows: [['a|b', '1']] })).toBe('| name | qty |\n| --- | --: |\n| a\\|b | 1 |')
  })

  it('adds a blank row and drops a column', () => {
    expect(insertRow(table, 1).rows[1]).toEqual(['', ''])
    expect(deleteColumn(table, 0).header).toEqual(['qty'])
  })

  it('sorts rows by a column', () => {
    expect(sortByColumn(table, 0, 'asc').rows.map((row) => row[0])).toEqual(['apple', 'pear'])
  })
})

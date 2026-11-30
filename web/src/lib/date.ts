import type { Dayjs } from 'dayjs'
import dayjs from 'dayjs'

/** 界面统一年月日格式 */
export const DATE_FMT = 'YYYY-MM-DD'

export function formatDate(value?: string | Dayjs | null): string {
  if (!value) return '—'
  const d = dayjs(value)
  return d.isValid() ? d.format(DATE_FMT) : '—'
}

/** 选中的自然日 → 当天结束时刻 RFC3339（过期语义） */
export function dateToExpiryISO(value?: Dayjs | null): string | undefined {
  if (!value || !value.isValid()) return undefined
  return value.endOf('day').toISOString()
}

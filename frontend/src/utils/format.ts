import { DEFAULT_TIMEZONE, resolveTimezone } from './timezone'

const idrNumberFormatter = new Intl.NumberFormat('id-ID', {
  maximumFractionDigits: 0,
})

const SHORT_MONTHS_ID = [
  'Jan',
  'Feb',
  'Mar',
  'Apr',
  'Mei',
  'Jun',
  'Jul',
  'Agu',
  'Sep',
  'Okt',
  'Nov',
  'Des',
] as const

export function formatIDR(amount: number): string {
  const safeInt = Number.isFinite(amount) ? Math.trunc(amount) : 0
  const formatted = idrNumberFormatter.format(Math.abs(safeInt))
  return safeInt < 0 ? `-Rp ${formatted}` : `Rp ${formatted}`
}

export function formatIDRNumber(amount: number): string {
  const safeInt = Number.isFinite(amount) ? Math.trunc(amount) : 0
  return idrNumberFormatter.format(safeInt)
}

export function parseDigitsToInt(raw: string): number {
  const digits = raw.replace(/\D/g, '')
  if (!digits) {
    return 0
  }
  const parsed = Number.parseInt(digits, 10)
  return Number.isFinite(parsed) ? parsed : 0
}

export function formatLocalDate(value: string, timezone = DEFAULT_TIMEZONE): string {
  const dateOnlyMatch = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value.trim())
  if (dateOnlyMatch) {
    const year = dateOnlyMatch[1]
    const monthIdx = Number.parseInt(dateOnlyMatch[2], 10) - 1
    const day = Number.parseInt(dateOnlyMatch[3], 10)
    const monthName = SHORT_MONTHS_ID[monthIdx]
    if (monthName && day >= 1 && day <= 31) {
      return `${day} ${monthName} ${year}`
    }
  }

  const parsed = new Date(value)
  if (Number.isNaN(parsed.getTime())) {
    return value
  }

  const parts = new Intl.DateTimeFormat('en-US', {
    timeZone: resolveTimezone(timezone),
    year: 'numeric',
    month: 'numeric',
    day: 'numeric',
  }).formatToParts(parsed)

  const day = parts.find((p) => p.type === 'day')?.value
  const month = Number.parseInt(parts.find((p) => p.type === 'month')?.value ?? '', 10) - 1
  const year = parts.find((p) => p.type === 'year')?.value
  const monthName = SHORT_MONTHS_ID[month]

  if (day && monthName && year) {
    return `${day} ${monthName} ${year}`
  }
  return value
}

export function formatLocalTime(isoUtc: string, timezone = DEFAULT_TIMEZONE): string {
  const parsed = new Date(isoUtc)
  if (Number.isNaN(parsed.getTime())) {
    return '--:--'
  }

  const formatted = new Intl.DateTimeFormat('id-ID', {
    timeZone: resolveTimezone(timezone),
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  }).format(parsed)

  return formatted.replace('.', ':')
}

export function formatLocalDateTime(isoUtc: string, timezone = DEFAULT_TIMEZONE): string {
  return `${formatLocalDate(isoUtc, timezone)}, ${formatLocalTime(isoUtc, timezone)}`
}

export function formatLiveClock(date: Date, timezone = DEFAULT_TIMEZONE): string {
  const formatted = new Intl.DateTimeFormat('id-ID', {
    timeZone: resolveTimezone(timezone),
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false,
  }).format(date)

  return formatted.replace(/\./g, ':')
}

export function getNextLocalDate(yyyyMmDd: string): string {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(yyyyMmDd.trim())
  if (!match) {
    return yyyyMmDd
  }
  const year = Number.parseInt(match[1], 10)
  const monthIdx = Number.parseInt(match[2], 10) - 1
  const day = Number.parseInt(match[3], 10)
  const next = new Date(Date.UTC(year, monthIdx, day + 1))
  const ny = next.getUTCFullYear()
  const nm = String(next.getUTCMonth() + 1).padStart(2, '0')
  const nd = String(next.getUTCDate()).padStart(2, '0')
  return `${ny}-${nm}-${nd}`
}

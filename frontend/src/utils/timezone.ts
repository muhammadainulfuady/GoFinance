export const DEFAULT_TIMEZONE = 'Asia/Jakarta'

export function isValidTimezone(tz: string): boolean {
  if (!tz) {
    return false
  }
  try {
    Intl.DateTimeFormat(undefined, { timeZone: tz })
    return true
  } catch {
    return false
  }
}

export function getClientTimezone(): string {
  try {
    const detected = Intl.DateTimeFormat().resolvedOptions().timeZone?.trim()
    if (detected && detected !== 'Local' && isValidTimezone(detected)) {
      return detected
    }
  } catch {
    // Fallback to Asia/Jakarta when browser Intl API is unavailable.
  }
  return DEFAULT_TIMEZONE
}

export function resolveTimezone(tz?: string | null): string {
  const trimmed = tz?.trim() ?? ''
  return isValidTimezone(trimmed) ? trimmed : DEFAULT_TIMEZONE
}

export function formatTimezoneLabel(tz?: string | null): string {
  const resolved = resolveTimezone(tz)
  if (resolved === 'Asia/Jakarta' || resolved === 'Asia/Pontianak') return 'WIB'
  if (resolved === 'Asia/Makassar') return 'WITA'
  if (resolved === 'Asia/Jayapura') return 'WIT'
  return resolved
}

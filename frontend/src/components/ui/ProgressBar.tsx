export type ProgressBarTone = 'default' | 'warning' | 'danger'
export type ProgressBarSize = 'sm' | 'md' | 'lg'

export interface ProgressBarProps {
  value: number
  max?: number
  tone?: ProgressBarTone
  size?: ProgressBarSize
  label?: string
  className?: string
}

const TONE_CLASSES: Record<ProgressBarTone, string> = {
  default: 'clay-progress-fill-default',
  warning: 'clay-progress-fill-warning',
  danger: 'clay-progress-fill-danger',
}

const SIZE_CLASSES: Record<ProgressBarSize, string> = {
  sm: 'h-2.5 p-0.5',
  md: 'h-4 p-0.5',
  lg: 'h-6 p-1',
}

export function ProgressBar({
  value,
  max = 100,
  tone = 'default',
  size = 'md',
  label = 'Progres pemakaian jatah',
  className = '',
}: ProgressBarProps) {
  const safeMax = max > 0 ? max : 100
  const clampedValue = Math.max(0, Math.min(value, safeMax))
  const percentage = Math.round((clampedValue / safeMax) * 100)

  return (
    <div
      role="progressbar"
      aria-label={label}
      aria-valuenow={clampedValue}
      aria-valuemin={0}
      aria-valuemax={safeMax}
      className={[
        'clay-progress-track w-full overflow-hidden rounded-full',
        SIZE_CLASSES[size],
        className,
      ]
        .filter(Boolean)
        .join(' ')}
    >
      <div
        className={['h-full rounded-full transition-all duration-300', TONE_CLASSES[tone]].join(' ')}
        style={{ width: `${percentage}%` }}
      />
    </div>
  )
}

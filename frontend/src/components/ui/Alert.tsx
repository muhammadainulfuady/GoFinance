import type { ReactNode } from 'react'
import { BiCheckCircle, BiError, BiErrorCircle, BiInfoCircle } from 'react-icons/bi'

export type AlertVariant = 'info' | 'success' | 'warning' | 'danger'
export type AlertSize = 'sm' | 'md' | 'lg'

export interface AlertProps {
  variant?: AlertVariant
  size?: AlertSize
  title?: string
  message: string
  action?: ReactNode
  className?: string
}

const VARIANT_CLASSES: Record<AlertVariant, string> = {
  info: 'clay-card-ocean text-[#082f49]',
  success: 'clay-card-savings text-[#065f46]',
  warning:
    'bg-gradient-to-br from-[#ffffff] via-[#fffbeb] to-[#fef3c7] border-[1.5px] border-white/90 text-[#92400e] shadow-[0_14px_28px_-12px_rgba(180,83,9,0.22),inset_2px_3px_6px_rgba(255,255,255,0.95),inset_-2px_-3px_8px_rgba(180,83,9,0.12)]',
  danger:
    'bg-gradient-to-br from-[#ffffff] via-[#fef2f2] to-[#fee2e2] border-[1.5px] border-white/90 text-[#991b1b] shadow-[0_14px_28px_-12px_rgba(185,28,28,0.22),inset_2px_3px_6px_rgba(255,255,255,0.95),inset_-2px_-3px_8px_rgba(185,28,28,0.12)]',
}

const ICON_BADGE_CLASSES: Record<AlertVariant, string> = {
  info: 'clay-btn-primary',
  success: 'clay-btn-savings',
  warning:
    'bg-gradient-to-br from-[#d97706] to-[#b45309] border border-white/40 text-white shadow-[0_8px_16px_-6px_rgba(180,83,9,0.45),inset_2px_2px_4px_rgba(255,255,255,0.45)]',
  danger: 'clay-btn-danger',
}

const CONTAINER_SIZE_CLASSES: Record<AlertSize, string> = {
  sm: 'rounded-[18px] p-3 text-xs',
  md: 'rounded-[22px] p-4 text-sm',
  lg: 'rounded-[26px] p-5 text-base',
}

const ICON_SIZE_CLASSES: Record<AlertSize, string> = {
  sm: 'h-7 w-7 rounded-xl',
  md: 'h-9 w-9 rounded-2xl',
  lg: 'h-11 w-11 rounded-2xl',
}

function renderAlertIcon(variant: AlertVariant, size: AlertSize) {
  const iconClass = size === 'lg' ? 'h-5 w-5 shrink-0' : 'h-4 w-4 shrink-0'
  switch (variant) {
    case 'success':
      return <BiCheckCircle className={iconClass} aria-hidden="true" />
    case 'warning':
      return <BiError className={iconClass} aria-hidden="true" />
    case 'danger':
      return <BiErrorCircle className={iconClass} aria-hidden="true" />
    default:
      return <BiInfoCircle className={iconClass} aria-hidden="true" />
  }
}

export function Alert({
  variant = 'info',
  size = 'md',
  title,
  message,
  action,
  className = '',
}: AlertProps) {
  const isUrgent = variant === 'danger' || variant === 'warning'

  return (
    <div
      role={isUrgent ? 'alert' : 'status'}
      className={[CONTAINER_SIZE_CLASSES[size], VARIANT_CLASSES[variant], className]
        .filter(Boolean)
        .join(' ')}
    >
      <div className="flex items-start gap-3">
        <span
          className={[
            'pointer-events-none inline-flex shrink-0 items-center justify-center',
            ICON_SIZE_CLASSES[size],
            ICON_BADGE_CLASSES[variant],
          ].join(' ')}
        >
          {renderAlertIcon(variant, size)}
        </span>
        <div className="min-w-0 flex-1 space-y-1.5">
          {title ? <p className="font-bold">{title}</p> : null}
          <p className="leading-relaxed">{message}</p>
          {action ? <div className="pt-1">{action}</div> : null}
        </div>
      </div>
    </div>
  )
}

import type { ReactNode } from 'react'

export type BadgeVariant = 'neutral' | 'info' | 'success' | 'warning' | 'danger'
export type BadgeSize = 'sm' | 'md' | 'lg'

export interface BadgeProps {
  variant?: BadgeVariant
  size?: BadgeSize
  icon?: ReactNode
  className?: string
  children: ReactNode
}

const VARIANT_CLASSES: Record<BadgeVariant, string> = {
  neutral: 'bg-gradient-to-br from-white to-[#eef4f8] text-ink border border-white/85',
  info: 'bg-gradient-to-br from-white via-[#e0f2fe] to-[#bae6fd]/80 text-[#075985] border border-white/85',
  success: 'bg-gradient-to-br from-white via-[#d1fae5] to-[#a7f3d0]/80 text-[#065f46] border border-white/85',
  warning: 'bg-gradient-to-br from-white via-[#fef3c7] to-[#fde68a]/85 text-[#92400e] border border-white/85',
  danger: 'bg-gradient-to-br from-white via-[#fee2e2] to-[#fecaca]/85 text-[#991b1b] border border-white/85',
}

const SIZE_CLASSES: Record<BadgeSize, string> = {
  sm: 'px-2.5 py-0.5 text-[11px]',
  md: 'px-3.5 py-1.5 text-xs',
  lg: 'px-4.5 py-2 text-sm',
}

export function Badge({
  variant = 'neutral',
  size = 'md',
  icon,
  className = '',
  children,
}: BadgeProps) {
  return (
    <span
      className={[
        'clay-badge inline-flex items-center gap-1.5 rounded-full font-bold tracking-tight',
        VARIANT_CLASSES[variant],
        SIZE_CLASSES[size],
        className,
      ]
        .filter(Boolean)
        .join(' ')}
    >
      {icon ? (
        <span className="inline-flex shrink-0 items-center" aria-hidden="true">
          {icon}
        </span>
      ) : null}
      <span>{children}</span>
    </span>
  )
}

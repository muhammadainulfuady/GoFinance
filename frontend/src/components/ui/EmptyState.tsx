import type { ReactNode } from 'react'

export type EmptyStateSize = 'sm' | 'md' | 'lg'

export interface EmptyStateProps {
  icon?: ReactNode
  title: string
  description: string
  size?: EmptyStateSize
  action?: ReactNode
  className?: string
}

const CONTAINER_SIZE_CLASSES: Record<EmptyStateSize, string> = {
  sm: 'rounded-[20px] px-4 py-6',
  md: 'rounded-[24px] px-6 py-10',
  lg: 'rounded-[28px] px-8 py-14',
}

const ICON_SIZE_CLASSES: Record<EmptyStateSize, string> = {
  sm: 'mb-3 h-11 w-11 rounded-xl',
  md: 'mb-4 h-14 w-14 rounded-2xl',
  lg: 'mb-5 h-16 w-16 rounded-2xl',
}

const TITLE_SIZE_CLASSES: Record<EmptyStateSize, string> = {
  sm: 'text-sm font-extrabold text-ink',
  md: 'text-base font-extrabold text-ink',
  lg: 'text-lg font-extrabold text-ink',
}

export function EmptyState({
  icon,
  title,
  description,
  size = 'md',
  action,
  className = '',
}: EmptyStateProps) {
  return (
    <div
      className={[
        'clay-inset flex flex-col items-center justify-center text-center',
        CONTAINER_SIZE_CLASSES[size],
        className,
      ]
        .filter(Boolean)
        .join(' ')}
    >
      {icon ? (
        <div
          className={[
            'clay-emblem inline-flex items-center justify-center text-white',
            ICON_SIZE_CLASSES[size],
          ].join(' ')}
          aria-hidden="true"
        >
          {icon}
        </div>
      ) : null}
      <h3 className={TITLE_SIZE_CLASSES[size]}>{title}</h3>
      <p className="mt-1.5 max-w-sm text-xs leading-relaxed text-ink-secondary sm:text-sm">
        {description}
      </p>
      {action ? <div className="mt-5">{action}</div> : null}
    </div>
  )
}

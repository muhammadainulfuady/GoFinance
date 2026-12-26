import type { HTMLAttributes, ReactNode } from 'react'

export type CardVariant = 'default' | 'inset' | 'elevated' | 'savings'
export type CardSize = 'sm' | 'md' | 'lg'
export type CardPadding = CardSize

export interface CardProps extends HTMLAttributes<HTMLDivElement> {
  variant?: CardVariant
  size?: CardSize
  padding?: CardPadding
  children: ReactNode
}

const VARIANT_CLASSES: Record<CardVariant, string> = {
  default: 'clay-card text-ink',
  inset: 'clay-inset text-ink',
  elevated: 'clay-card-ocean text-ink',
  savings: 'clay-card-savings text-savings-text',
}

const SIZE_CLASSES: Record<CardSize, string> = {
  sm: 'rounded-[18px] p-3.5 text-xs',
  md: 'rounded-[24px] p-5 text-sm',
  lg: 'rounded-[28px] p-7 text-base',
}

export function Card({
  variant = 'default',
  size,
  padding,
  className = '',
  children,
  ...props
}: CardProps) {
  const resolvedSize: CardSize = size ?? padding ?? 'md'

  return (
    <div
      className={[VARIANT_CLASSES[variant], SIZE_CLASSES[resolvedSize], className]
        .filter(Boolean)
        .join(' ')}
      {...props}
    >
      {children}
    </div>
  )
}

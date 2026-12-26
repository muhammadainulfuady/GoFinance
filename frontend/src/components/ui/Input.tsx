import { useId } from 'react'
import type { InputHTMLAttributes, ReactNode } from 'react'
import { BiErrorCircle } from 'react-icons/bi'

export type InputSize = 'sm' | 'md' | 'lg'
export type InputVariant = 'inset' | 'outline'

export interface InputProps extends Omit<InputHTMLAttributes<HTMLInputElement>, 'size'> {
  label: string
  description?: string
  error?: string
  size?: InputSize
  variant?: InputVariant
  leftIcon?: ReactNode
  rightSlot?: ReactNode
}

const SIZE_CLASSES: Record<InputSize, string> = {
  sm: 'min-h-9 text-xs py-1.5 rounded-xl',
  md: 'min-h-11 text-sm py-2.5 rounded-2xl',
  lg: 'min-h-12 text-base py-3 rounded-2xl',
}

const VARIANT_CLASSES: Record<InputVariant, string> = {
  outline: 'clay-input',
  inset: 'clay-inset focus:bg-white focus:border-brand',
}

export function Input({
  id,
  label,
  description,
  error,
  size = 'md',
  variant = 'outline',
  leftIcon,
  rightSlot,
  disabled = false,
  className = '',
  ...props
}: InputProps) {
  const generatedId = useId()
  const inputId = id ?? generatedId
  const descriptionId = `${inputId}-desc`
  const errorId = `${inputId}-err`

  const describedBy = [
    description ? descriptionId : null,
    error ? errorId : null,
  ]
    .filter(Boolean)
    .join(' ') || undefined

  return (
    <div className="space-y-1.5">
      <label htmlFor={inputId} className="block text-sm font-semibold text-ink">
        {label}
      </label>

      <div className="relative flex items-center">
        {leftIcon ? (
          <span
            className="pointer-events-none absolute left-3 inline-flex h-7 w-7 items-center justify-center rounded-xl clay-badge bg-gradient-to-br from-[#e0f2fe] to-[#d1fae5] text-brand"
            aria-hidden="true"
          >
            {leftIcon}
          </span>
        ) : null}

        <input
          id={inputId}
          disabled={disabled}
          aria-invalid={Boolean(error) || undefined}
          aria-describedby={describedBy}
          className={[
            'w-full text-ink placeholder:text-ink-muted transition-all duration-150',
            'disabled:bg-slate-100 disabled:text-ink-secondary disabled:shadow-none',
            SIZE_CLASSES[size],
            VARIANT_CLASSES[variant],
            error ? 'border-danger focus:border-danger' : '',
            leftIcon ? 'pl-12' : 'px-4',
            rightSlot ? 'pr-12' : leftIcon ? 'pr-4' : '',
            className,
          ]
            .filter(Boolean)
            .join(' ')}
          {...props}
        />

        {rightSlot ? (
          <div className="absolute right-2 flex items-center">{rightSlot}</div>
        ) : null}
      </div>

      {description ? (
        <p id={descriptionId} className="text-xs text-ink-secondary">
          {description}
        </p>
      ) : null}

      {error ? (
        <p id={errorId} className="flex items-center gap-1.5 text-xs font-medium text-danger" role="alert">
          <BiErrorCircle className="h-4 w-4 shrink-0" aria-hidden="true" />
          <span>{error}</span>
        </p>
      ) : null}
    </div>
  )
}

import { useId } from 'react'
import { BiErrorCircle } from 'react-icons/bi'
import { formatIDRNumber, parseDigitsToInt } from '../../utils/format'

export type NominalInputSize = 'sm' | 'md' | 'lg'

export interface NominalInputProps {
  id?: string
  label: string
  value: number
  onChange: (value: number) => void
  size?: NominalInputSize
  presets?: number[]
  error?: string
  helperText?: string
  disabled?: boolean
  placeholder?: string
}

const CONTAINER_SIZE_CLASSES: Record<NominalInputSize, string> = {
  sm: 'min-h-10 rounded-xl p-1',
  md: 'min-h-13 rounded-2xl p-1.5',
  lg: 'min-h-15 rounded-2xl p-2',
}

const PREFIX_SIZE_CLASSES: Record<NominalInputSize, string> = {
  sm: 'h-8 px-2.5 text-xs rounded-lg',
  md: 'h-10 px-3.5 text-sm rounded-xl',
  lg: 'h-11 px-4 text-base rounded-xl',
}

const INPUT_SIZE_CLASSES: Record<NominalInputSize, string> = {
  sm: 'px-2 py-1 text-sm',
  md: 'px-2 py-2 text-lg',
  lg: 'px-2.5 py-2.5 text-xl',
}

const PRESET_SIZE_CLASSES: Record<NominalInputSize, string> = {
  sm: 'min-h-9 rounded-xl px-3 py-1.5 text-xs',
  md: 'min-h-11 rounded-2xl px-4 py-2 text-xs',
  lg: 'min-h-12 rounded-2xl px-5 py-2.5 text-sm',
}

export function NominalInput({
  id,
  label,
  value,
  onChange,
  size = 'md',
  presets = [],
  error,
  helperText,
  disabled = false,
  placeholder = '0',
}: NominalInputProps) {
  const generatedId = useId()
  const inputId = id ?? generatedId
  const helperId = `${inputId}-helper`
  const errorId = `${inputId}-err`

  const describedBy = [
    helperText ? helperId : null,
    error ? errorId : null,
  ]
    .filter(Boolean)
    .join(' ') || undefined

  const formattedValue = value > 0 ? formatIDRNumber(value) : ''

  return (
    <div className="space-y-3">
      <label htmlFor={inputId} className="block text-sm font-semibold text-ink">
        {label}
      </label>

      <div
        className={[
          'clay-input flex items-center gap-2 transition-all duration-150',
          CONTAINER_SIZE_CLASSES[size],
          error ? 'border-danger focus-within:border-danger' : '',
          disabled ? 'opacity-65' : '',
        ].join(' ')}
      >
        <span
          className={[
            'clay-btn-secondary pointer-events-none inline-flex items-center font-extrabold text-brand',
            PREFIX_SIZE_CLASSES[size],
          ].join(' ')}
          aria-hidden="true"
        >
          Rp
        </span>

        <input
          id={inputId}
          type="text"
          inputMode="numeric"
          autoComplete="off"
          value={formattedValue}
          disabled={disabled}
          placeholder={placeholder}
          aria-invalid={Boolean(error) || undefined}
          aria-describedby={describedBy}
          onChange={(event) => {
            onChange(parseDigitsToInt(event.target.value))
          }}
          className={[
            'w-full bg-transparent font-extrabold text-ink tabular-nums placeholder:font-medium placeholder:text-ink-muted focus:outline-none',
            INPUT_SIZE_CLASSES[size],
          ].join(' ')}
        />
      </div>

      {presets.length > 0 ? (
        <div className="flex flex-wrap gap-2.5" role="group" aria-label="Pilihan nominal cepat">
          {presets.map((preset) => {
            const isSelected = value === preset
            return (
              <button
                key={preset}
                type="button"
                disabled={disabled}
                onClick={() => onChange(preset)}
                className={[
                  'font-bold tabular-nums transition-all duration-150 motion-reduce:transform-none',
                  'disabled:opacity-55',
                  PRESET_SIZE_CLASSES[size],
                  isSelected ? 'clay-btn-primary' : 'clay-btn-outline',
                ].join(' ')}
              >
                Rp {formatIDRNumber(preset)}
              </button>
            )
          })}
        </div>
      ) : null}

      {helperText ? (
        <p id={helperId} className="text-xs text-ink-secondary">
          {helperText}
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

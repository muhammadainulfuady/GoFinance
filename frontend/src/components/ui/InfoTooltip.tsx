import { useEffect, useId, useRef, useState } from 'react'
import { BiInfoCircle } from 'react-icons/bi'

export type InfoTooltipSize = 'sm' | 'md' | 'lg'
export type InfoTooltipTone = 'brand' | 'savings' | 'neutral'
export type InfoTooltipAlign = 'left' | 'right'

export interface InfoTooltipProps {
  content: string
  title?: string
  label?: string
  size?: InfoTooltipSize
  tone?: InfoTooltipTone
  align?: InfoTooltipAlign
  className?: string
}

const TRIGGER_SIZE_CLASSES: Record<InfoTooltipSize, string> = {
  sm: 'h-9 w-9 text-base',
  md: 'h-11 w-11 text-lg',
  lg: 'h-12 w-12 text-xl',
}

const POPOVER_SIZE_CLASSES: Record<InfoTooltipSize, string> = {
  sm: 'w-56 p-3 text-xs',
  md: 'w-64 p-3.5 text-xs',
  lg: 'w-72 p-4 text-sm',
}

const TONE_CLASSES: Record<InfoTooltipTone, string> = {
  brand: 'clay-btn-secondary text-brand',
  savings:
    'clay-badge border-[1.5px] border-white/90 bg-gradient-to-br from-white via-[#ecfdf5] to-[#d1fae5] text-savings-text hover:-translate-y-0.5',
  neutral: 'clay-btn-outline text-ink-secondary',
}

export function InfoTooltip({
  content,
  title,
  label = 'Lihat informasi tambahan',
  size = 'md',
  tone = 'brand',
  align = 'right',
  className = '',
}: InfoTooltipProps) {
  const [open, setOpen] = useState(false)
  const containerRef = useRef<HTMLDivElement | null>(null)
  const tooltipId = useId()

  useEffect(() => {
    if (!open) {
      return
    }

    const handlePointerDown = (event: MouseEvent) => {
      if (containerRef.current && !containerRef.current.contains(event.target as Node)) {
        setOpen(false)
      }
    }

    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setOpen(false)
      }
    }

    document.addEventListener('mousedown', handlePointerDown)
    window.addEventListener('keydown', handleKeyDown)
    return () => {
      document.removeEventListener('mousedown', handlePointerDown)
      window.removeEventListener('keydown', handleKeyDown)
    }
  }, [open])

  return (
    <div ref={containerRef} className={`relative inline-flex ${className}`}>
      <button
        type="button"
        aria-label={label}
        aria-expanded={open}
        aria-controls={tooltipId}
        onClick={() => setOpen((prev) => !prev)}
        className={[
          'inline-flex shrink-0 items-center justify-center rounded-full transition-transform',
          TRIGGER_SIZE_CLASSES[size],
          TONE_CLASSES[tone],
        ].join(' ')}
      >
        <BiInfoCircle aria-hidden="true" />
      </button>

      {open ? (
        <div
          id={tooltipId}
          role="tooltip"
          className={[
            'clay-card absolute top-full z-50 mt-2 max-w-[calc(100vw-2rem)] rounded-2xl border border-[#b7dce6] bg-white leading-relaxed text-ink shadow-[0_20px_40px_-10px_rgba(8,47,73,0.26)]',
            POPOVER_SIZE_CLASSES[size],
            align === 'right' ? 'right-0' : 'left-0',
          ].join(' ')}
        >
          {title ? <p className="mb-1 font-extrabold text-ink">{title}</p> : null}
          <p className="font-medium text-ink-secondary">{content}</p>
        </div>
      ) : null}
    </div>
  )
}

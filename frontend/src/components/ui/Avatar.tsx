import { useState } from 'react'

export type AvatarSize = 'sm' | 'md' | 'lg'
export type AvatarVariant = 'brand' | 'savings' | 'soft'

export interface AvatarProps {
  name: string
  src?: string | null
  size?: AvatarSize
  variant?: AvatarVariant
  className?: string
}

const SIZE_CLASSES: Record<AvatarSize, string> = {
  sm: 'h-9 w-9 rounded-xl text-xs',
  md: 'h-11 w-11 rounded-2xl text-sm',
  lg: 'h-16 w-16 rounded-[20px] text-lg',
}

const PIXEL_DIMENSIONS: Record<AvatarSize, number> = {
  sm: 36,
  md: 44,
  lg: 64,
}

const VARIANT_CLASSES: Record<AvatarVariant, string> = {
  brand: 'clay-emblem text-white',
  savings: 'clay-btn-savings pointer-events-none text-white',
  soft: 'clay-btn-secondary pointer-events-none text-ink',
}

function getInitials(name: string): string {
  const words = name
    .trim()
    .split(/\s+/)
    .filter(Boolean)

  if (words.length === 0) {
    return 'GF'
  }
  if (words.length === 1) {
    return words[0].slice(0, 2).toUpperCase()
  }
  return `${words[0][0]}${words[words.length - 1][0]}`.toUpperCase()
}

export function Avatar({
  name,
  src,
  size = 'md',
  variant = 'brand',
  className = '',
}: AvatarProps) {
  const [failedSrc, setFailedSrc] = useState<string | null>(null)
  const cleanSrc = src?.trim() || null
  const showImage = Boolean(cleanSrc && failedSrc !== cleanSrc)
  const dim = PIXEL_DIMENSIONS[size]

  if (showImage && cleanSrc) {
    return (
      <span
        className={[
          'clay-badge relative inline-flex shrink-0 overflow-hidden border-2 border-white/90 bg-white',
          SIZE_CLASSES[size],
          className,
        ]
          .filter(Boolean)
          .join(' ')}
      >
        <img
          src={cleanSrc}
          alt={name ? `Foto profil ${name}` : 'Foto profil'}
          width={dim}
          height={dim}
          onError={() => setFailedSrc(cleanSrc)}
          className="h-full w-full object-cover"
        />
      </span>
    )
  }

  return (
    <span
      role="img"
      aria-label={name ? `Avatar ${name}` : 'Avatar pengguna'}
      className={[
        'inline-flex shrink-0 select-none items-center justify-center font-extrabold tracking-tight',
        SIZE_CLASSES[size],
        VARIANT_CLASSES[variant],
        className,
      ]
        .filter(Boolean)
        .join(' ')}
    >
      {getInitials(name)}
    </span>
  )
}

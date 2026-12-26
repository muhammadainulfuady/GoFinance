import { BiChevronRight } from 'react-icons/bi'
import { Avatar } from './Avatar'
import type { AvatarSize, AvatarVariant } from './Avatar'

export type ProfileChipSize = AvatarSize
export type ProfileChipVariant = 'clay' | 'soft'

export interface ProfileChipProps {
  name: string
  subtitle?: string
  avatarUrl?: string | null
  size?: ProfileChipSize
  variant?: ProfileChipVariant
  avatarVariant?: AvatarVariant
  onClick?: () => void
  className?: string
}

const CONTAINER_SIZE_CLASSES: Record<ProfileChipSize, string> = {
  sm: 'min-h-11 gap-2.5 rounded-2xl px-2.5 py-1.5',
  md: 'min-h-13 gap-3 rounded-2xl px-3.5 py-2',
  lg: 'min-h-18 gap-3.5 rounded-[22px] px-4 py-3',
}

const NAME_SIZE_CLASSES: Record<ProfileChipSize, string> = {
  sm: 'text-xs font-bold',
  md: 'text-sm font-bold',
  lg: 'text-base font-extrabold',
}

const SUBTITLE_SIZE_CLASSES: Record<ProfileChipSize, string> = {
  sm: 'text-[11px]',
  md: 'text-xs',
  lg: 'text-xs sm:text-sm',
}

export function ProfileChip({
  name,
  subtitle,
  avatarUrl,
  size = 'md',
  variant = 'clay',
  avatarVariant = 'brand',
  onClick,
  className = '',
}: ProfileChipProps) {
  const surfaceClass =
    variant === 'soft'
      ? onClick
        ? 'clay-btn-secondary'
        : 'clay-card-ocean'
      : onClick
        ? 'clay-btn-outline'
        : 'clay-card'

  const innerContent = (
    <>
      <Avatar name={name} src={avatarUrl} size={size} variant={avatarVariant} />
      <span className="min-w-0 flex-1 text-left">
        <span className={['block truncate text-ink', NAME_SIZE_CLASSES[size]].join(' ')}>
          {name}
        </span>
        {subtitle ? (
          <span className={['block truncate text-ink-secondary', SUBTITLE_SIZE_CLASSES[size]].join(' ')}>
            {subtitle}
          </span>
        ) : null}
      </span>
      {onClick ? (
        <BiChevronRight className="h-5 w-5 shrink-0 text-brand" aria-hidden="true" />
      ) : null}
    </>
  )

  const sharedClass = [
    'inline-flex max-w-full items-center transition-all duration-150 motion-reduce:transform-none',
    surfaceClass,
    CONTAINER_SIZE_CLASSES[size],
    className,
  ]
    .filter(Boolean)
    .join(' ')

  if (onClick) {
    return (
      <button type="button" onClick={onClick} className={sharedClass}>
        {innerContent}
      </button>
    )
  }

  return <div className={sharedClass}>{innerContent}</div>
}

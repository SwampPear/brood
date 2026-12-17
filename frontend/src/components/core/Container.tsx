import type { ComponentProps } from 'react'

interface ContainerProps extends ComponentProps<'div'> {
  bg?: boolean
}

export function Container({ bg = true, className = '', ...props }: ContainerProps) {
  return <div className={`min-h-0 min-w-0 overflow-hidden ${bg ? 'rounded-sm bg-surface-raised' : ''} ${className}`} {...props} />
}

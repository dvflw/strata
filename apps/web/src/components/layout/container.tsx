import type { ReactNode } from 'react'

const sizeMap = {
  xs: 'max-w-lg',
  sm: 'max-w-2xl',
  base: 'max-w-5xl',
  lg: 'max-w-6xl',
  xl: 'max-w-7xl',
  '2xl': 'max-w-screen-2xl',
} as const

type ContainerSize = keyof typeof sizeMap

interface ContainerProps {
  size?: ContainerSize
  children: ReactNode
  className?: string
}

export function Container({ size = 'base', children, className = '' }: ContainerProps) {
  return (
    <div className={`mx-auto w-full px-4 sm:px-6 lg:px-8 ${sizeMap[size]} ${className}`}>
      {children}
    </div>
  )
}

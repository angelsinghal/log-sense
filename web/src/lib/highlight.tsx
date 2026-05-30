import { Fragment } from 'react'
import { cn } from '@/lib/utils'

function escapeRegex(value: string) {
  return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
}

function queryTerms(query: string): string[] {
  return query
    .trim()
    .split(/\s+/)
    .filter((term) => term.length > 0)
}

export function HighlightText({
  text,
  query,
  className,
}: {
  text: string
  query: string
  className?: string
}) {
  const terms = queryTerms(query)
  if (!text || terms.length === 0) {
    return <span className={className}>{text || '—'}</span>
  }

  const pattern = new RegExp(`(${terms.map(escapeRegex).join('|')})`, 'gi')
  const parts = text.split(pattern)

  return (
    <span className={className}>
      {parts.map((part, index) => {
        const matched = terms.some((term) => part.toLowerCase() === term.toLowerCase())
        if (!matched) {
          return <Fragment key={`${index}-${part}`}>{part}</Fragment>
        }
        return (
          <mark
            key={`${index}-${part}`}
            className={cn(
              'rounded-sm bg-amber-200/90 px-0.5 font-medium text-amber-950',
              'dark:bg-amber-500/35 dark:text-amber-100',
            )}
          >
            {part}
          </mark>
        )
      })}
    </span>
  )
}

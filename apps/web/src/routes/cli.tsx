import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { useEffect, useRef, useState } from 'react'
import { useSession } from '~/lib/auth-client'
import { approveDeviceCode } from '~/lib/server-fns'
import { Button } from '~/components/ui/button'

const CODE_LENGTH = 8
const CODE_ALPHABET = /[^A-Z0-9]/g

export const Route = createFileRoute('/cli')({
  validateSearch: (search: Record<string, unknown>) => ({
    code: typeof search.code === 'string' ? search.code : undefined,
  }),
  component: CliAuthPage,
})

type Status = 'idle' | 'approving' | 'approved' | 'error'

function normalizeCode(raw: string): string {
  return raw.toUpperCase().replace(CODE_ALPHABET, '').slice(0, CODE_LENGTH)
}

function CliAuthPage() {
  const navigate = useNavigate()
  const { data: session, isPending } = useSession()
  const search = Route.useSearch()

  const [code, setCode] = useState(() => normalizeCode(search.code ?? ''))
  const [status, setStatus] = useState<Status>('idle')
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (!isPending && !session?.user) {
      const next = search.code ? `/cli?code=${search.code}` : '/cli'
      navigate({ to: '/login', search: { next } as Record<string, string> })
    }
  }, [isPending, session, navigate, search.code])

  async function handleApprove(event: React.FormEvent) {
    event.preventDefault()
    if (code.length !== CODE_LENGTH) return
    const formatted = `${code.slice(0, 4)}-${code.slice(4)}`
    setStatus('approving')
    setError(null)
    try {
      await approveDeviceCode({ data: { userCode: formatted } })
      setStatus('approved')
    } catch (err) {
      setStatus('error')
      setError(err instanceof Error ? err.message : 'Approval failed')
    }
  }

  if (isPending) return null

  return (
    <div className="flex min-h-dvh items-center justify-center p-6">
      <div className="w-full max-w-md">
        <h1 className="mb-2 text-2xl font-bold tracking-tight">Authorize CLI</h1>
        <p className="mb-8 text-sm text-muted-foreground">
          Enter the code shown in your terminal to connect the Strata CLI to this
          account.
        </p>

        {status === 'approved' ? (
          <div className="selection-frame rounded-sm border border-primary bg-card p-6 text-center shadow-sm">
            <p className="mb-2 font-medium text-primary">CLI authorized</p>
            <p className="text-sm text-muted-foreground">
              You can return to your terminal — the CLI will finish logging in
              automatically.
            </p>
          </div>
        ) : (
          <form onSubmit={handleApprove} className="flex flex-col items-center gap-6">
            <CodeInput value={code} onChange={setCode} />
            {error && <p className="text-sm text-destructive">{error}</p>}
            <Button
              type="submit"
              variant="outline-primary"
              size="lg"
              disabled={status === 'approving' || code.length !== CODE_LENGTH}
              className="w-full"
            >
              {status === 'approving' ? 'Authorizing…' : 'Authorize CLI'}
            </Button>
          </form>
        )}
      </div>
    </div>
  )
}

function CodeInput({
  value,
  onChange,
}: {
  value: string
  onChange: (next: string) => void
}) {
  const inputRefs = useRef<Array<HTMLInputElement | null>>([])

  useEffect(() => {
    if (value.length === 0) return
    const target = Math.min(value.length, CODE_LENGTH - 1)
    inputRefs.current[target]?.focus()
    // Only run once on mount — handles the `?code=` pre-fill case.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  function setCharAt(index: number, char: string) {
    const filtered = char.toUpperCase().replace(CODE_ALPHABET, '').slice(0, 1)
    if (!filtered) {
      const chars = value.split('')
      chars[index] = ''
      onChange(chars.join('').replace(/\s/g, ''))
      return
    }
    const chars = value.padEnd(index, ' ').split('').slice(0, CODE_LENGTH)
    chars[index] = filtered
    onChange(chars.join('').replace(/\s/g, ''))
    if (index < CODE_LENGTH - 1) {
      inputRefs.current[index + 1]?.focus()
    }
  }

  function handleKeyDown(index: number, event: React.KeyboardEvent<HTMLInputElement>) {
    if (event.key === 'Backspace') {
      if (!value[index] && index > 0) {
        event.preventDefault()
        const chars = value.split('')
        chars[index - 1] = ''
        onChange(chars.join(''))
        inputRefs.current[index - 1]?.focus()
      }
      return
    }
    if (event.key === 'ArrowLeft' && index > 0) {
      event.preventDefault()
      inputRefs.current[index - 1]?.focus()
    }
    if (event.key === 'ArrowRight' && index < CODE_LENGTH - 1) {
      event.preventDefault()
      inputRefs.current[index + 1]?.focus()
    }
  }

  function handlePaste(event: React.ClipboardEvent<HTMLInputElement>) {
    event.preventDefault()
    const pasted = normalizeCode(event.clipboardData.getData('text'))
    if (!pasted) return
    onChange(pasted)
    const focusIndex = Math.min(pasted.length, CODE_LENGTH - 1)
    inputRefs.current[focusIndex]?.focus()
  }

  const box = (index: number) => (
    <input
      key={index}
      ref={(el) => {
        inputRefs.current[index] = el
      }}
      type="text"
      inputMode="text"
      autoComplete="off"
      maxLength={1}
      value={value[index] ?? ''}
      onChange={(event) => setCharAt(index, event.target.value)}
      onKeyDown={(event) => handleKeyDown(index, event)}
      onPaste={handlePaste}
      onFocus={(event) => event.currentTarget.select()}
      className="size-12 rounded-sm border border-border bg-card text-center font-mono text-xl uppercase caret-primary transition-colors focus:border-primary focus:outline-none"
    />
  )

  return (
    <div className="flex items-center justify-center gap-2">
      {[0, 1, 2, 3].map(box)}
      <span className="text-muted-foreground select-none">&minus;</span>
      {[4, 5, 6, 7].map(box)}
    </div>
  )
}

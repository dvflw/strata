import { createFileRoute } from '@tanstack/react-router'
import { useState } from 'react'

export const Route = createFileRoute('/auth/device')({
  component: DevicePage,
})

function DevicePage() {
  const [code, setCode] = useState('')
  const [status, setStatus] = useState<'idle' | 'success' | 'error'>('idle')
  const [message, setMessage] = useState<string | null>(null)

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    setMessage(null)
    try {
      const res = await fetch('/api/auth/device/confirm', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ code: code.trim().toUpperCase() }),
      })
      if (res.ok) {
        setStatus('success')
        setMessage('Device authorized. You may close this window and return to the CLI.')
      } else {
        const json = (await res.json()) as { error?: { message?: string } }
        setStatus('error')
        setMessage(json.error?.message ?? 'Invalid or expired code.')
      }
    } catch {
      setStatus('error')
      setMessage('Network error. Please try again.')
    }
  }

  return (
    <div className="flex min-h-dvh items-center justify-center p-4">
      <div className="w-full max-w-sm">
        <h1 className="mb-2 text-2xl font-bold">Authorize CLI</h1>
        <p className="mb-6 text-sm text-muted-foreground">
          Enter the code shown in your terminal to authorize the Strata CLI.
        </p>

        {status === 'success' ? (
          <div className="rounded-sm border bg-card p-4 shadow-sm">
            <p className="text-sm">{message}</p>
          </div>
        ) : (
          <form onSubmit={handleSubmit} className="flex flex-col gap-4">
            <div className="flex flex-col gap-1">
              <label htmlFor="device-code" className="text-sm font-medium">
                Device code
              </label>
              <input
                id="device-code"
                type="text"
                required
                value={code}
                onChange={(e) => setCode(e.target.value)}
                className="rounded-sm border bg-background px-3 py-2 font-mono text-sm uppercase tracking-widest"
                placeholder="XXXX-XXXX"
                maxLength={9}
              />
            </div>
            {status === 'error' && message && (
              <p className="text-sm text-destructive">{message}</p>
            )}
            <button
              type="submit"
              className="rounded-sm bg-primary px-4 py-2 text-sm font-medium text-primary-foreground"
            >
              Authorize
            </button>
          </form>
        )}
      </div>
    </div>
  )
}

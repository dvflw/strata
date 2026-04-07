import { createFileRoute } from '@tanstack/react-router'
import { useState } from 'react'
import { listSecrets, setSecret, updateSecret, deleteSecret } from '~/lib/server-fns'
import { SecretRow } from '~/components/secret-row'
import type { Secret } from '~/lib/api'

export const Route = createFileRoute('/projects/$projectId/environments/$envId')({
  loader: async ({ params }) => {
    return listSecrets({ data: { envId: params.envId } })
  },
  component: SecretsPage,
})

function SecretsPage() {
  const { envId } = Route.useParams()
  const initialSecrets = Route.useLoaderData()
  const [secrets, setSecrets] = useState<Secret[]>(initialSecrets)
  const [adding, setAdding] = useState(false)
  const [newKey, setNewKey] = useState('')
  const [newValue, setNewValue] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  function parseDotEnv(text: string): Array<{ key: string; value: string }> {
    const entries: Array<{ key: string; value: string }> = []
    for (const line of text.split(/\r?\n/)) {
      const trimmed = line.trim()
      if (!trimmed || trimmed.startsWith('#')) continue
      const match = trimmed.match(/^(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.*)$/)
      if (!match) continue
      let value = match[2].trim()
      if ((value.startsWith('"') && value.endsWith('"')) || (value.startsWith("'") && value.endsWith("'"))) {
        value = value.slice(1, -1)
      }
      entries.push({ key: match[1], value })
    }
    return entries
  }

  async function upsertMany(entries: Array<{ key: string; value: string }>) {
    setSubmitting(true)
    setError(null)
    try {
      const results = await Promise.all(
        entries.map((entry) => setSecret({ data: { envId, key: entry.key, value: entry.value } })),
      )
      setSecrets((prev) => {
        const next = [...prev]
        for (const secret of results) {
          const idx = next.findIndex((s) => s.key === secret.key)
          if (idx >= 0) next[idx] = secret
          else next.push(secret)
        }
        return next
      })
      setNewKey('')
      setNewValue('')
      setAdding(false)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to add secret')
    } finally {
      setSubmitting(false)
    }
  }

  async function handleAdd(e: React.FormEvent) {
    e.preventDefault()
    if (!newKey.trim()) return
    await upsertMany([{ key: newKey.trim(), value: newValue }])
  }

  function handleKeyPaste(e: React.ClipboardEvent<HTMLInputElement>) {
    const text = e.clipboardData.getData('text')
    if (!text.includes('=')) return
    const entries = parseDotEnv(text)
    if (entries.length === 0) return
    e.preventDefault()
    upsertMany(entries)
  }

  async function handleUpdate(oldKey: string, newKey: string, value: string) {
    if (oldKey !== newKey) {
      await deleteSecret({ data: { envId, key: oldKey } })
      const secret = await setSecret({ data: { envId, key: newKey, value } })
      setSecrets((prev) => prev.map((s) => (s.key === oldKey ? secret : s)))
    } else {
      const secret = await updateSecret({ data: { envId, key: oldKey, value } })
      setSecrets((prev) => prev.map((s) => (s.key === oldKey ? secret : s)))
    }
  }

  async function handleDelete(key: string) {
    await deleteSecret({ data: { envId, key } })
    setSecrets((prev) => prev.filter((s) => s.key !== key))
  }

  function copyAsDotEnv() {
    const text = secrets.map((s) => `${s.key}=${s.value}`).join('\n')
    navigator.clipboard.writeText(text)
  }

  return (
    <div>
      <div className="mb-4 flex items-center justify-between gap-4">
        <h2 className="text-lg font-semibold">Secrets</h2>
        <div className="flex gap-2">
          {secrets.length > 0 && (
            <button
              onClick={copyAsDotEnv}
              className="rounded-sm border px-3 py-1.5 text-sm hover:bg-accent"
            >
              Copy as .env
            </button>
          )}
          {!adding && (
            <button
              onClick={() => setAdding(true)}
              className="rounded-sm bg-primary px-3 py-1.5 text-sm font-medium text-primary-foreground"
            >
              Add secret
            </button>
          )}
        </div>
      </div>

      {adding && (
        <form
          onSubmit={handleAdd}
          className="mb-4 flex items-end gap-3 rounded-sm border bg-card p-4 shadow-sm"
        >
          <div className="flex flex-1 flex-col gap-1">
            <label htmlFor="secret-key" className="text-sm font-medium">
              Key
            </label>
            <input
              id="secret-key"
              type="text"
              required
              autoFocus
              value={newKey}
              onChange={(e) => setNewKey(e.target.value)}
              onPaste={handleKeyPaste}
              className="rounded-sm border bg-background px-3 py-2 font-mono text-sm"
              placeholder="DATABASE_URL (or paste .env)"
            />
          </div>
          <div className="flex flex-1 flex-col gap-1">
            <label htmlFor="secret-value" className="text-sm font-medium">
              Value
            </label>
            <input
              id="secret-value"
              type="text"
              value={newValue}
              onChange={(e) => setNewValue(e.target.value)}
              className="rounded-sm border bg-background px-3 py-2 font-mono text-sm"
              placeholder="postgres://..."
            />
          </div>
          {error && <p className="text-sm text-destructive">{error}</p>}
          <div className="flex gap-2">
            <button
              type="submit"
              disabled={submitting}
              className="rounded-sm bg-primary px-4 py-2 text-sm font-medium text-primary-foreground disabled:opacity-50"
            >
              {submitting ? 'Adding…' : 'Add'}
            </button>
            <button
              type="button"
              onClick={() => {
                setAdding(false)
                setNewKey('')
                setNewValue('')
                setError(null)
              }}
              className="rounded-sm border px-4 py-2 text-sm hover:bg-accent"
            >
              Cancel
            </button>
          </div>
        </form>
      )}

      {secrets.length === 0 && !adding ? (
        <div className="rounded-sm border bg-card p-6 shadow-sm text-center">
          <p className="text-muted-foreground">No secrets yet.</p>
        </div>
      ) : (
        <div className="rounded-sm border bg-card shadow-sm">
          <table className="w-full table-fixed">
            <colgroup>
              <col className="w-12" />
              <col className="w-64" />
              <col />
              <col className="w-28" />
            </colgroup>
            <thead>
              <tr className="border-b">
                <th></th>
                <th className="px-2 py-3 text-left text-sm font-medium text-muted-foreground">Key</th>
                <th className="px-2 py-3 text-left text-sm font-medium text-muted-foreground">Value</th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              {secrets.map((secret) => (
                <SecretRow
                  key={secret.key}
                  secret={secret}
                  onUpdate={handleUpdate}
                  onDelete={handleDelete}
                />
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}

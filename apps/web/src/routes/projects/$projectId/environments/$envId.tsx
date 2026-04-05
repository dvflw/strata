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

  async function handleAdd(e: React.FormEvent) {
    e.preventDefault()
    if (!newKey.trim()) return
    setSubmitting(true)
    setError(null)
    try {
      const secret = await setSecret({ data: { envId, key: newKey.trim(), value: newValue } })
      setSecrets((prev) => {
        const idx = prev.findIndex((s) => s.key === secret.key)
        if (idx >= 0) {
          const next = [...prev]
          next[idx] = secret
          return next
        }
        return [...prev, secret]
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

  async function handleUpdate(key: string, value: string) {
    const secret = await updateSecret({ data: { envId, key, value } })
    setSecrets((prev) => prev.map((s) => (s.key === key ? secret : s)))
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
              className="rounded-sm border bg-background px-3 py-2 font-mono text-sm"
              placeholder="DATABASE_URL"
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
          <table className="w-full">
            <thead>
              <tr className="border-b">
                <th className="py-3 pr-4 text-left text-sm font-medium text-muted-foreground">Key</th>
                <th className="py-3 pr-4 text-left text-sm font-medium text-muted-foreground">Value</th>
                <th className="py-3 pr-4 text-left text-sm font-medium text-muted-foreground">Version</th>
                <th className="py-3 text-right text-sm font-medium text-muted-foreground">Actions</th>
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

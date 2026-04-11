import { createFileRoute, Link, useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { Plus } from 'lucide-react'
import { listEnvironments, createEnvironment } from '~/lib/server-fns'
import type { Environment } from '~/lib/api'
import { Button } from '~/components/ui/button'
import { Input } from '~/components/ui/input'

export const Route = createFileRoute('/projects/$projectId/')({
  loader: async ({ params }) => {
    return listEnvironments({ data: { projectId: params.projectId } })
  },
  component: EnvironmentsPage,
})

function EnvironmentsPage() {
  const { projectId } = Route.useParams()
  const navigate = useNavigate()
  const initialEnvs = Route.useLoaderData()
  const [envs, setEnvs] = useState<Environment[]>(initialEnvs)
  const [creating, setCreating] = useState(false)
  const [newName, setNewName] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function handleCreate(e: React.FormEvent) {
    e.preventDefault()
    if (!newName.trim()) return
    setSubmitting(true)
    setError(null)
    try {
      const env = await createEnvironment({ data: { projectId, name: newName.trim() } })
      navigate({
        to: '/projects/$projectId/environments/$envId',
        params: { projectId, envId: env.id },
      })
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create environment')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div>
      <div className="mb-4 flex items-center justify-between gap-4">
        <h2 className="text-lg font-semibold">Environments</h2>
        {!creating && (
          <Button variant="outline-primary" onClick={() => setCreating(true)}>
            <Plus />
            New environment
          </Button>
        )}
      </div>

      {creating && (
        <form
          onSubmit={handleCreate}
          className="mb-4 flex items-end gap-3 rounded-sm border bg-card p-4 shadow-sm"
        >
          <div className="flex flex-1 flex-col gap-1">
            <label htmlFor="env-name" className="text-sm font-medium">
              Environment name
            </label>
            <Input
              id="env-name"
              type="text"
              required
              autoFocus
              value={newName}
              onChange={(e) => setNewName(e.target.value)}
              placeholder="production"
            />
          </div>
          {error && <p className="text-sm text-destructive">{error}</p>}
          <div className="flex gap-2">
            <Button type="submit" disabled={submitting}>
              {submitting ? 'Creating…' : 'Create'}
            </Button>
            <Button
              type="button"
              variant="outline"
              onClick={() => {
                setCreating(false)
                setNewName('')
                setError(null)
              }}
            >
              Cancel
            </Button>
          </div>
        </form>
      )}

      {envs.length === 0 && !creating ? (
        <div className="rounded-sm border bg-card p-6 shadow-sm text-center">
          <p className="text-muted-foreground">No environments yet.</p>
        </div>
      ) : (
        <div className="flex flex-col gap-2">
          {envs.map((env) => (
            <Link
              key={env.id}
              to="/projects/$projectId/environments/$envId"
              params={{ projectId, envId: env.id }}
              className="selection-frame flex items-center justify-between rounded-sm border border-border bg-card p-4 shadow-sm transition-colors hover:border-primary"
            >
              <span className="font-medium">{env.name}</span>
              <span className="text-sm text-muted-foreground">
                {new Date(env.created_at).toLocaleDateString()}
              </span>
            </Link>
          ))}
        </div>
      )}
    </div>
  )
}

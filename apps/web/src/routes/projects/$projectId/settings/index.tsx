import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { updateProject, deleteProject } from '~/lib/server-fns'

export const Route = createFileRoute('/projects/$projectId/settings/')({
  component: GeneralSettingsPage,
})

function GeneralSettingsPage() {
  const { projectId } = Route.useParams()
  const navigate = useNavigate()
  const [name, setName] = useState('')
  const [saving, setSaving] = useState(false)
  const [deleting, setDeleting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [success, setSuccess] = useState(false)

  async function handleRename(e: React.FormEvent) {
    e.preventDefault()
    if (!name.trim()) return
    setSaving(true)
    setError(null)
    setSuccess(false)
    try {
      await updateProject({ data: { id: projectId, name: name.trim() } })
      setSuccess(true)
      setName('')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to rename project')
    } finally {
      setSaving(false)
    }
  }

  async function handleDelete() {
    if (!confirm('Delete this project and all its data? This cannot be undone.')) return
    setDeleting(true)
    setError(null)
    try {
      await deleteProject({ data: { id: projectId } })
      navigate({ to: '/dashboard' })
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete project')
      setDeleting(false)
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <div className="max-w-md rounded-sm border bg-card p-6 shadow-sm">
        <h2 className="mb-4 text-base font-semibold">Rename project</h2>
        <form onSubmit={handleRename} className="flex flex-col gap-4">
          <div className="flex flex-col gap-1">
            <label htmlFor="project-name" className="text-sm font-medium">
              New name
            </label>
            <input
              id="project-name"
              type="text"
              required
              value={name}
              onChange={(e) => setName(e.target.value)}
              className="rounded-sm border bg-background px-3 py-2 text-sm"
              placeholder="my-project"
            />
          </div>
          {error && <p className="text-sm text-destructive">{error}</p>}
          {success && <p className="text-sm">Project renamed successfully.</p>}
          <button
            type="submit"
            disabled={saving}
            className="self-start rounded-sm bg-primary px-4 py-2 text-sm font-medium text-primary-foreground disabled:opacity-50"
          >
            {saving ? 'Saving…' : 'Save'}
          </button>
        </form>
      </div>

      <div className="max-w-md rounded-sm border border-destructive/40 bg-card p-6 shadow-sm">
        <h2 className="mb-2 text-base font-semibold">Danger zone</h2>
        <p className="mb-4 text-sm text-muted-foreground">
          Permanently delete this project, all environments, and all secrets.
        </p>
        <button
          onClick={handleDelete}
          disabled={deleting}
          className="rounded-sm border border-destructive px-4 py-2 text-sm text-destructive hover:bg-destructive/10 disabled:opacity-50"
        >
          {deleting ? 'Deleting…' : 'Delete project'}
        </button>
      </div>
    </div>
  )
}

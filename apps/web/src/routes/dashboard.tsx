import { createFileRoute, useNavigate } from '@tanstack/react-router'
import { useState, useEffect } from 'react'
import { useSession } from '~/lib/auth-client'
import { Nav } from '~/components/nav'
import { ProjectCard } from '~/components/project-card'
import { listOrgs, listProjects, createProject } from '~/lib/server-fns'
import type { Project, Organization } from '~/lib/api'

export const Route = createFileRoute('/dashboard')({
  component: DashboardPage,
})

function DashboardPage() {
  const { data: session, isPending } = useSession()
  const navigate = useNavigate()
  const [org, setOrg] = useState<Organization | null>(null)
  const [projects, setProjects] = useState<Project[]>([])
  const [loading, setLoading] = useState(true)
  const [creating, setCreating] = useState(false)
  const [newName, setNewName] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (isPending) return
    if (!session?.user) {
      navigate({ to: '/login' })
      return
    }

    async function loadData() {
      try {
        const orgs = await listOrgs()
        const firstOrg = orgs[0] as Organization | undefined
        if (firstOrg) {
          setOrg(firstOrg)
          const projectList = await listProjects({ data: { orgId: firstOrg.id } })
          setProjects(projectList)
        }
      } catch {
        // not authenticated or API down
      } finally {
        setLoading(false)
      }
    }

    loadData()
  }, [isPending, session, navigate])

  if (isPending || loading) return null

  async function handleCreateProject(e: React.FormEvent) {
    e.preventDefault()
    if (!org || !newName.trim()) return
    setSubmitting(true)
    setError(null)
    try {
      const project = await createProject({ data: { orgId: org.id, name: newName.trim() } })
      setProjects((prev) => [...prev, project])
      setNewName('')
      setCreating(false)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create project')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="min-h-dvh">
      <Nav />
      <main className="mx-auto max-w-7xl p-4">
        <div className="mb-6 flex items-center justify-between gap-4">
          <h1 className="text-2xl font-bold">Projects</h1>
          {!creating && (
            <button
              onClick={() => setCreating(true)}
              className="rounded-sm bg-primary px-4 py-2 text-sm font-medium text-primary-foreground"
            >
              New project
            </button>
          )}
        </div>

        {creating && (
          <form
            onSubmit={handleCreateProject}
            className="mb-6 flex items-end gap-3 rounded-sm border bg-card p-4 shadow-sm"
          >
            <div className="flex flex-1 flex-col gap-1">
              <label htmlFor="project-name" className="text-sm font-medium">
                Project name
              </label>
              <input
                id="project-name"
                type="text"
                required
                autoFocus
                value={newName}
                onChange={(e) => setNewName(e.target.value)}
                className="rounded-sm border bg-background px-3 py-2 text-sm"
                placeholder="my-project"
              />
            </div>
            {error && <p className="text-sm text-destructive">{error}</p>}
            <div className="flex gap-2">
              <button
                type="submit"
                disabled={submitting}
                className="rounded-sm bg-primary px-4 py-2 text-sm font-medium text-primary-foreground disabled:opacity-50"
              >
                {submitting ? 'Creating…' : 'Create'}
              </button>
              <button
                type="button"
                onClick={() => {
                  setCreating(false)
                  setNewName('')
                  setError(null)
                }}
                className="rounded-sm border px-4 py-2 text-sm hover:bg-accent"
              >
                Cancel
              </button>
            </div>
          </form>
        )}

        {!org && (
          <div className="rounded-sm border bg-card p-6 shadow-sm">
            <p className="text-muted-foreground">No organization found. Contact your administrator.</p>
          </div>
        )}

        {org && projects.length === 0 && !creating && (
          <div className="rounded-sm border bg-card p-6 shadow-sm text-center">
            <p className="text-muted-foreground">No projects yet. Create your first one.</p>
          </div>
        )}

        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {projects.map((project) => (
            <ProjectCard key={project.id} project={project} />
          ))}
        </div>
      </main>
    </div>
  )
}

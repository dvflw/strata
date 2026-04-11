import { createFileRoute, Link, useNavigate } from '@tanstack/react-router'
import { useState, useEffect } from 'react'
import { Plus } from 'lucide-react'
import {
  useReactTable,
  getCoreRowModel,
  createColumnHelper,
} from '@tanstack/react-table'
import { useSession } from '~/lib/auth-client'
import { Nav } from '~/components/nav'
import { Container } from '~/components/layout/container'
import { Button } from '~/components/ui/button'
import { Input } from '~/components/ui/input'
import { listProjects, createProject } from '~/lib/server-fns'
import type { Project } from '~/lib/api'

export const Route = createFileRoute('/dashboard')({
  component: DashboardPage,
})

const columnHelper = createColumnHelper<Project>()

const columns = [
  columnHelper.accessor('name', {
    header: 'Name',
    cell: (info) => <span className="font-medium">{info.getValue()}</span>,
  }),
  columnHelper.accessor('created_at', {
    header: 'Created',
    cell: (info) => (
      <span className="text-muted-foreground">
        {new Date(info.getValue()).toLocaleDateString()}
      </span>
    ),
  }),
]

function DashboardPage() {
  const { data: session, isPending } = useSession()
  const navigate = useNavigate()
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
        const projectList = await listProjects()
        setProjects(projectList)
      } catch {
        // not authenticated or API down
      } finally {
        setLoading(false)
      }
    }

    loadData()
  }, [isPending, session, navigate])

  const table = useReactTable({
    data: projects,
    columns,
    getCoreRowModel: getCoreRowModel(),
  })

  if (isPending || loading) return null

  async function handleCreateProject(e: React.FormEvent) {
    e.preventDefault()
    if (!newName.trim()) return
    setSubmitting(true)
    setError(null)
    try {
      const project = await createProject({ data: { name: newName.trim() } })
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
      <main className="py-6">
        <Container>
          <div className="mb-6 flex items-center justify-between gap-4">
            <h1 className="text-2xl font-bold">Projects</h1>
            {!creating && (
              <Button variant="outline-primary" onClick={() => setCreating(true)}>
                <Plus />
                New project
              </Button>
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
                <Input
                  id="project-name"
                  type="text"
                  required
                  autoFocus
                  value={newName}
                  onChange={(e) => setNewName(e.target.value)}
                  placeholder="my-project"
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

          {projects.length === 0 && !creating ? (
            <div className="rounded-sm border bg-card p-6 shadow-sm text-center">
              <p className="text-muted-foreground">No projects yet. Create your first one.</p>
            </div>
          ) : (
            <div className="flex flex-col gap-2">
              {table.getRowModel().rows.map((row) => (
                <Link
                  key={row.original.id}
                  to="/projects/$projectId"
                  params={{ projectId: row.original.id }}
                  className="selection-frame flex items-center justify-between rounded-sm border border-border bg-card p-4 shadow-sm transition-colors hover:border-primary"
                >
                  <span className="font-medium">{row.original.name}</span>
                  <span className="text-sm text-muted-foreground">
                    {new Date(row.original.created_at).toLocaleDateString()}
                  </span>
                </Link>
              ))}
            </div>
          )}
        </Container>
      </main>
    </div>
  )
}

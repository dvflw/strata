import { createFileRoute, Outlet } from '@tanstack/react-router'
import { Nav } from '~/components/nav'
import { EnvTabs } from '~/components/env-tabs'
import { getProject } from '~/lib/server-fns'

export const Route = createFileRoute('/projects/$projectId')({
  loader: async ({ params }) => {
    return getProject({ data: { id: params.projectId } })
  },
  component: ProjectLayout,
})

function ProjectLayout() {
  const project = Route.useLoaderData()
  const { projectId } = Route.useParams()

  return (
    <div className="min-h-dvh">
      <Nav />
      <main className="mx-auto max-w-7xl p-4">
        <h1 className="mb-4 text-2xl font-bold">{project.name}</h1>
        <EnvTabs projectId={projectId} />
        <div className="mt-6">
          <Outlet />
        </div>
      </main>
    </div>
  )
}

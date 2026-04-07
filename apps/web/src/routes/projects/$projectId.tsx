import { createFileRoute, Outlet } from '@tanstack/react-router'
import { Nav } from '~/components/nav'
import { Container } from '~/components/layout/container'
import { ProjectSidebar } from '~/components/project-sidebar'
import { SidebarProvider, SidebarInset } from '~/components/ui/sidebar'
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
    <div className="flex min-h-dvh flex-col">
      <Nav />
      <SidebarProvider style={{ minHeight: 0 }} className="flex-1">
        <ProjectSidebar project={project} projectId={projectId} />
        <SidebarInset>
          <main className="py-6">
            <Container>
              <h1 className="mb-6 text-2xl font-bold tracking-tight">{project.name}</h1>
              <Outlet />
            </Container>
          </main>
        </SidebarInset>
      </SidebarProvider>
    </div>
  )
}

import { createFileRoute, Outlet } from '@tanstack/react-router'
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
    <SidebarProvider className="h-dvh">
      <ProjectSidebar project={project} projectId={projectId} />
      <SidebarInset className="flex min-h-0 flex-col overflow-hidden">
        <main className="flex-1 overflow-auto py-6">
          <Container>
            <Outlet />
          </Container>
        </main>
      </SidebarInset>
    </SidebarProvider>
  )
}

import { Link, useRouterState } from '@tanstack/react-router'
import { Layers, Settings } from 'lucide-react'
import type { Project } from '~/lib/api'
import {
  Sidebar,
  SidebarContent,
  SidebarGroup,
  SidebarGroupContent,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarMenuSub,
  SidebarMenuSubButton,
  SidebarMenuSubItem,
} from '~/components/ui/sidebar'

type Props = {
  project: Project
  projectId: string
}

export function ProjectSidebar({ project, projectId }: Props) {
  const location = useRouterState({ select: (s) => s.location.pathname })

  const isEnvsActive =
    location === `/projects/${projectId}` ||
    location.startsWith(`/projects/${projectId}/environments`)

  const isSettingsActive = location.startsWith(`/projects/${projectId}/settings`)
  const isGeneralActive = location === `/projects/${projectId}/settings`
  const isMembersActive = location === `/projects/${projectId}/settings/members`
  const isAuditActive = location === `/projects/${projectId}/settings/audit-log`

  return (
    <Sidebar collapsible="none" className="border-r">
      <SidebarHeader className="px-4 py-3 border-b">
        <p className="text-sm font-semibold truncate">{project.name}</p>
      </SidebarHeader>

      <SidebarContent>
        <SidebarGroup>
          <SidebarGroupContent>
            <SidebarMenu>
              <SidebarMenuItem>
                <SidebarMenuButton asChild isActive={isEnvsActive}>
                  <Link to="/projects/$projectId" params={{ projectId }}>
                    <Layers />
                    <span>Environments</span>
                  </Link>
                </SidebarMenuButton>
              </SidebarMenuItem>

              <SidebarMenuItem>
                <SidebarMenuButton asChild isActive={isSettingsActive}>
                  <Link to="/projects/$projectId/settings" params={{ projectId }}>
                    <Settings />
                    <span>Settings</span>
                  </Link>
                </SidebarMenuButton>

                {isSettingsActive && (
                  <SidebarMenuSub>
                    <SidebarMenuSubItem>
                      <SidebarMenuSubButton asChild isActive={isGeneralActive}>
                        <Link to="/projects/$projectId/settings" params={{ projectId }}>
                          General
                        </Link>
                      </SidebarMenuSubButton>
                    </SidebarMenuSubItem>
                    <SidebarMenuSubItem>
                      <SidebarMenuSubButton asChild isActive={isMembersActive}>
                        <Link
                          to="/projects/$projectId/settings/members"
                          params={{ projectId }}
                        >
                          Members
                        </Link>
                      </SidebarMenuSubButton>
                    </SidebarMenuSubItem>
                    <SidebarMenuSubItem>
                      <SidebarMenuSubButton asChild isActive={isAuditActive}>
                        <Link
                          to="/projects/$projectId/settings/audit-log"
                          params={{ projectId }}
                        >
                          Audit Log
                        </Link>
                      </SidebarMenuSubButton>
                    </SidebarMenuSubItem>
                  </SidebarMenuSub>
                )}
              </SidebarMenuItem>
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
      </SidebarContent>
    </Sidebar>
  )
}

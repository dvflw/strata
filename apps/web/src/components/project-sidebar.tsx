import { Link, useNavigate, useRouterState } from '@tanstack/react-router'
import { CogIcon, Layers, LogOutIcon, Settings, UserIcon } from 'lucide-react'
import type { Project } from '~/lib/api'
import { signOut } from '~/lib/auth-client'
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarMenuSub,
  SidebarMenuSubButton,
  SidebarMenuSubItem,
} from '~/components/ui/sidebar'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '~/components/ui/dropdown-menu'

type Props = {
  project: Project
  projectId: string
}

export function ProjectSidebar({ project, projectId }: Props) {
  const location = useRouterState({ select: (s) => s.location.pathname })
  const navigate = useNavigate()

  async function handleSignOut() {
    await signOut()
    navigate({ to: '/login' })
  }

  const isEnvsActive =
    location === `/projects/${projectId}` ||
    location.startsWith(`/projects/${projectId}/environments`)

  const isSettingsActive = location.startsWith(`/projects/${projectId}/settings`)
  const isGeneralActive = location === `/projects/${projectId}/settings`
  const isMembersActive = location === `/projects/${projectId}/settings/members`
  const isAuditActive = location === `/projects/${projectId}/settings/audit-log`

  return (
    <Sidebar collapsible="none" className="border-r">
      <SidebarHeader className="flex-row items-center gap-0 px-4 py-6">
        <Link to="/dashboard" className="text-3xl font-bold tracking-tight">
          Strata
        </Link>
      </SidebarHeader>

      <SidebarContent>
        <SidebarGroup>
          <SidebarGroupLabel className="truncate">{project.name}</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              <SidebarMenuItem>
                <SidebarMenuButton
                  asChild
                  isActive={isEnvsActive}
                  className="selection-frame overflow-visible border border-transparent hover:border-primary hover:bg-transparent data-[active=true]:bg-foreground/5 data-[active=true]:text-primary"
                >
                  <Link to="/projects/$projectId" params={{ projectId }}>
                    <Layers />
                    <span>Environments</span>
                  </Link>
                </SidebarMenuButton>
              </SidebarMenuItem>

              <SidebarMenuItem>
                <SidebarMenuButton
                  asChild
                  isActive={isSettingsActive}
                  className="selection-frame overflow-visible border border-transparent hover:border-primary hover:bg-transparent data-[active=true]:bg-foreground/5 data-[active=true]:text-primary"
                >
                  <Link to="/projects/$projectId/settings" params={{ projectId }}>
                    <Settings />
                    <span>Settings</span>
                  </Link>
                </SidebarMenuButton>

                {isSettingsActive && (
                  <SidebarMenuSub>
                    <SidebarMenuSubItem>
                      <SidebarMenuSubButton
                        asChild
                        isActive={isGeneralActive}
                        className="selection-frame overflow-visible border border-transparent hover:border-primary hover:bg-transparent data-[active=true]:bg-foreground/5 data-[active=true]:font-medium data-[active=true]:text-primary"
                      >
                        <Link to="/projects/$projectId/settings" params={{ projectId }}>
                          General
                        </Link>
                      </SidebarMenuSubButton>
                    </SidebarMenuSubItem>
                    <SidebarMenuSubItem>
                      <SidebarMenuSubButton
                        asChild
                        isActive={isMembersActive}
                        className="selection-frame overflow-visible border border-transparent hover:border-primary hover:bg-transparent data-[active=true]:bg-foreground/5 data-[active=true]:font-medium data-[active=true]:text-primary"
                      >
                        <Link
                          to="/projects/$projectId/settings/members"
                          params={{ projectId }}
                        >
                          Members
                        </Link>
                      </SidebarMenuSubButton>
                    </SidebarMenuSubItem>
                    <SidebarMenuSubItem>
                      <SidebarMenuSubButton
                        asChild
                        isActive={isAuditActive}
                        className="selection-frame overflow-visible border border-transparent hover:border-primary hover:bg-transparent data-[active=true]:bg-foreground/5 data-[active=true]:font-medium data-[active=true]:text-primary"
                      >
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

      <SidebarFooter className="p-2">
        <SidebarMenu>
          <SidebarMenuItem>
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <SidebarMenuButton className="selection-frame overflow-visible border border-transparent hover:border-primary hover:bg-transparent data-[state=open]:border-primary data-[state=open]:bg-transparent">
                  <UserIcon />
                  <span>Account</span>
                </SidebarMenuButton>
              </DropdownMenuTrigger>
              <DropdownMenuContent side="top" align="start">
                <DropdownMenuItem asChild>
                  <Link to="/settings">
                    <CogIcon />
                    Settings
                  </Link>
                </DropdownMenuItem>
                <DropdownMenuItem onSelect={handleSignOut}>
                  <LogOutIcon />
                  Logout
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarFooter>
    </Sidebar>
  )
}

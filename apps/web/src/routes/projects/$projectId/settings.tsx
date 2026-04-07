import { createFileRoute, Outlet, Link, useRouterState } from '@tanstack/react-router'

export const Route = createFileRoute('/projects/$projectId/settings')({
  component: SettingsLayout,
})

function SettingsLayout() {
  const { projectId } = Route.useParams()
  const location = useRouterState({ select: (s) => s.location.pathname })

  const tabs = [
    { label: 'General', to: `/projects/${projectId}/settings` },
    { label: 'Members', to: `/projects/${projectId}/settings/members` },
    { label: 'Audit Log', to: `/projects/${projectId}/settings/audit-log` },
  ]

  return (
    <div className="flex flex-col gap-6">
      <nav className="flex gap-1 border-b">
        {tabs.map((tab) => {
          const isActive = location === tab.to
          return (
            <Link
              key={tab.to}
              to={tab.to}
              className={
                isActive
                  ? 'border-b-2 border-primary px-4 py-2 text-sm font-medium'
                  : 'px-4 py-2 text-sm text-muted-foreground hover:text-foreground'
              }
            >
              {tab.label}
            </Link>
          )
        })}
      </nav>
      <Outlet />
    </div>
  )
}

import { Link, useRouterState } from '@tanstack/react-router'

type Tab = {
  label: string
  to: string
}

type Props = {
  projectId: string
}

export function EnvTabs({ projectId }: Props) {
  const location = useRouterState({ select: (s) => s.location.pathname })

  const tabs: Tab[] = [
    { label: 'Environments', to: `/projects/${projectId}` },
    { label: 'Members', to: `/projects/${projectId}/members` },
    { label: 'Audit Log', to: `/projects/${projectId}/audit-log` },
    { label: 'Settings', to: `/projects/${projectId}/settings` },
  ]

  return (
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
  )
}

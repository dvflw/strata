import { createFileRoute } from '@tanstack/react-router'
import { useSession } from '~/lib/auth-client'
import { Nav } from '~/components/nav'

export const Route = createFileRoute('/settings')({
  component: SettingsPage,
})

function SettingsPage() {
  const { data: session, isPending } = useSession()

  if (isPending) {
    return (
      <div className="min-h-dvh">
        <Nav />
        <main className="mx-auto max-w-7xl p-4">
          <p className="text-muted-foreground">Loading…</p>
        </main>
      </div>
    )
  }

  const user = session?.user

  return (
    <div className="min-h-dvh">
      <Nav />
      <main className="mx-auto max-w-7xl p-4">
        <h1 className="mb-6 text-2xl font-bold">Settings</h1>
        <div className="max-w-md rounded-sm border bg-card p-6 shadow-sm">
          <h2 className="mb-4 text-lg font-semibold">Profile</h2>
          <dl className="flex flex-col gap-3">
            <div>
              <dt className="text-sm text-muted-foreground">Name</dt>
              <dd className="mt-0.5 text-sm">{user?.name ?? '—'}</dd>
            </div>
            <div>
              <dt className="text-sm text-muted-foreground">Email</dt>
              <dd className="mt-0.5 text-sm">{user?.email ?? '—'}</dd>
            </div>
            <div>
              <dt className="text-sm text-muted-foreground">User ID</dt>
              <dd className="mt-0.5 font-mono text-xs text-muted-foreground">
                {user?.id ?? '—'}
              </dd>
            </div>
          </dl>
        </div>
      </main>
    </div>
  )
}

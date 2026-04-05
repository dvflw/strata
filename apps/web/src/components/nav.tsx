import { Link, useNavigate } from '@tanstack/react-router'
import { signOut } from '~/lib/auth-client'

export function Nav() {
  const navigate = useNavigate()

  async function handleSignOut() {
    await signOut()
    navigate({ to: '/login' })
  }

  return (
    <header className="border-b bg-card">
      <div className="mx-auto flex h-14 max-w-7xl items-center justify-between gap-4 px-4">
        <Link to="/" className="text-lg font-bold tracking-tight">
          Strata
        </Link>
        <nav className="flex items-center gap-4">
          <Link
            to="/settings"
            className="text-sm text-muted-foreground hover:underline"
          >
            Settings
          </Link>
          <button
            onClick={handleSignOut}
            className="text-sm text-muted-foreground hover:underline"
          >
            Sign out
          </button>
        </nav>
      </div>
    </header>
  )
}

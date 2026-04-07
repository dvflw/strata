import { Link, useNavigate } from '@tanstack/react-router'
import { signOut, useSession } from '~/lib/auth-client'
import { Container } from '~/components/layout/container'

export function Nav() {
  const navigate = useNavigate()
  const { data: session } = useSession()

  async function handleSignOut() {
    await signOut()
    navigate({ to: '/login' })
  }

  return (
    <header className="border-b bg-card">
      <Container>
        <div className="flex h-14 items-center justify-between gap-4">
        <Link
          to={session?.user ? '/dashboard' : '/'}
          className="text-lg font-bold tracking-tight"
        >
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
      </Container>
    </header>
  )
}

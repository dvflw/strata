import { createFileRoute, Link } from '@tanstack/react-router'
import { useSession } from '~/lib/auth-client'

export const Route = createFileRoute('/')({
  component: LandingPage,
})

function LandingPage() {
  const { data: session } = useSession()

  return (
    <div className="flex min-h-dvh flex-col items-center justify-center gap-8 p-8">
      <div className="text-center">
        <h1 className="text-4xl font-bold tracking-tight">Strata</h1>
        <p className="mt-3 text-lg text-muted-foreground">
          Encrypted environment secret management
        </p>
      </div>

      <div className="flex gap-3">
        {session?.user ? (
          <Link
            to="/dashboard"
            className="rounded-sm bg-primary px-6 py-2.5 text-sm font-medium text-primary-foreground"
          >
            Go to dashboard
          </Link>
        ) : (
          <>
            <Link
              to="/login"
              className="rounded-sm bg-primary px-6 py-2.5 text-sm font-medium text-primary-foreground"
            >
              Sign in
            </Link>
            <Link
              to="/register"
              className="rounded-sm border px-6 py-2.5 text-sm font-medium hover:bg-accent"
            >
              Create account
            </Link>
          </>
        )}
      </div>
    </div>
  )
}

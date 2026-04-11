import { createFileRoute, Link } from '@tanstack/react-router'
import { useSession } from '~/lib/auth-client'
import { Button } from '~/components/ui/button'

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
          <Button variant="outline-primary" size="lg" asChild>
            <Link to="/dashboard">Go to dashboard</Link>
          </Button>
        ) : (
          <>
            <Button variant="outline-primary" size="lg" asChild>
              <Link to="/login">Sign in</Link>
            </Button>
            <Button variant="outline" size="lg" asChild>
              <Link to="/register">Create account</Link>
            </Button>
          </>
        )}
      </div>
    </div>
  )
}

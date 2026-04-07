import { createRouter as createTanStackRouter } from '@tanstack/react-router'
import { routeTree } from './routeTree.gen'

export async function getRouter() {
  return createTanStackRouter({
    routeTree,
    defaultNotFoundComponent: () => <div className="flex min-h-dvh items-center justify-center"><p className="text-muted-foreground">Page not found</p></div>,
  })
}

declare module '@tanstack/react-router' {
  interface Register {
    router: Awaited<ReturnType<typeof getRouter>>
  }
}

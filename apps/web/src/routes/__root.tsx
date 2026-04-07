import { createRootRoute, Outlet, Scripts } from '@tanstack/react-router'
import type { ReactNode } from 'react'
import { TooltipProvider } from '~/components/ui/tooltip'
import '../styles/globals.css'

function RootDocument({ children }: { children: ReactNode }) {
  return (
    <html lang="en" className="dark">
      <head>
        <meta charSet="utf-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <title>Strata</title>
      </head>
      <body>
        <TooltipProvider>
          {children}
        </TooltipProvider>
        <Scripts />
      </body>
    </html>
  )
}

export const Route = createRootRoute({
  component: () => (
    <RootDocument>
      <Outlet />
    </RootDocument>
  ),
})

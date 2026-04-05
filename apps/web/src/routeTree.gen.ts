import type { AnyRoute } from '@tanstack/react-router'
import { createRootRoute, createRoute } from '@tanstack/react-router'

const rootRoute = createRootRoute()

declare module '@tanstack/router-core' {
  interface FileRoutesByPath {
    '/': {
      id: '/'
      path: '/'
      fullPath: '/'
      preLoaderRoute: AnyRoute
      parentRoute: typeof rootRoute
    }
    '/login': {
      id: '/login'
      path: '/login'
      fullPath: '/login'
      preLoaderRoute: AnyRoute
      parentRoute: typeof rootRoute
    }
    '/register': {
      id: '/register'
      path: '/register'
      fullPath: '/register'
      preLoaderRoute: AnyRoute
      parentRoute: typeof rootRoute
    }
    '/settings': {
      id: '/settings'
      path: '/settings'
      fullPath: '/settings'
      preLoaderRoute: AnyRoute
      parentRoute: typeof rootRoute
    }
    '/auth/device': {
      id: '/auth/device'
      path: '/auth/device'
      fullPath: '/auth/device'
      preLoaderRoute: AnyRoute
      parentRoute: typeof rootRoute
    }
    '/projects/$projectId': {
      id: '/projects/$projectId'
      path: '/projects/$projectId'
      fullPath: '/projects/$projectId'
      preLoaderRoute: AnyRoute
      parentRoute: typeof rootRoute
    }
    '/projects/$projectId/': {
      id: '/projects/$projectId/'
      path: '/'
      fullPath: '/projects/$projectId/'
      preLoaderRoute: AnyRoute
      parentRoute: AnyRoute
    }
    '/projects/$projectId/members': {
      id: '/projects/$projectId/members'
      path: '/members'
      fullPath: '/projects/$projectId/members'
      preLoaderRoute: AnyRoute
      parentRoute: AnyRoute
    }
    '/projects/$projectId/audit-log': {
      id: '/projects/$projectId/audit-log'
      path: '/audit-log'
      fullPath: '/projects/$projectId/audit-log'
      preLoaderRoute: AnyRoute
      parentRoute: AnyRoute
    }
    '/projects/$projectId/settings': {
      id: '/projects/$projectId/settings'
      path: '/settings'
      fullPath: '/projects/$projectId/settings'
      preLoaderRoute: AnyRoute
      parentRoute: AnyRoute
    }
    '/projects/$projectId/environments/$envId': {
      id: '/projects/$projectId/environments/$envId'
      path: '/environments/$envId'
      fullPath: '/projects/$projectId/environments/$envId'
      preLoaderRoute: AnyRoute
      parentRoute: AnyRoute
    }
  }
}

export { rootRoute }

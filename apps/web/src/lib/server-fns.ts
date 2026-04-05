import { createServerFn } from '@tanstack/react-start'
import { getCookie } from '@tanstack/react-start/server'
import { api } from './api'

function getSessionToken(): string {
  const token = getCookie('better-auth.session_token')
  if (!token) throw new Error('Not authenticated')
  return token
}

export const listOrgs = createServerFn({ method: 'GET' }).handler(async () => {
  return api.orgs.list(getSessionToken())
})

export const createOrg = createServerFn({ method: 'POST' })
  .inputValidator((data: { name: string }) => data)
  .handler(async (ctx) => {
    return api.orgs.create(getSessionToken(), ctx.data.name)
  })

export const listProjects = createServerFn({ method: 'GET' })
  .inputValidator((data: { orgId: string }) => data)
  .handler(async (ctx) => {
    return api.projects.list(getSessionToken(), ctx.data.orgId)
  })

export const createProject = createServerFn({ method: 'POST' })
  .inputValidator((data: { orgId: string; name: string }) => data)
  .handler(async (ctx) => {
    return api.projects.create(getSessionToken(), ctx.data.orgId, ctx.data.name)
  })

export const getProject = createServerFn({ method: 'GET' })
  .inputValidator((data: { id: string }) => data)
  .handler(async (ctx) => {
    return api.projects.get(getSessionToken(), ctx.data.id)
  })

export const updateProject = createServerFn({ method: 'POST' })
  .inputValidator((data: { id: string; name: string }) => data)
  .handler(async (ctx) => {
    return api.projects.update(getSessionToken(), ctx.data.id, ctx.data.name)
  })

export const deleteProject = createServerFn({ method: 'POST' })
  .inputValidator((data: { id: string }) => data)
  .handler(async (ctx) => {
    return api.projects.delete(getSessionToken(), ctx.data.id)
  })

export const listEnvironments = createServerFn({ method: 'GET' })
  .inputValidator((data: { projectId: string }) => data)
  .handler(async (ctx) => {
    return api.environments.list(getSessionToken(), ctx.data.projectId)
  })

export const createEnvironment = createServerFn({ method: 'POST' })
  .inputValidator((data: { projectId: string; name: string }) => data)
  .handler(async (ctx) => {
    return api.environments.create(getSessionToken(), ctx.data.projectId, ctx.data.name)
  })

export const listSecrets = createServerFn({ method: 'GET' })
  .inputValidator((data: { envId: string }) => data)
  .handler(async (ctx) => {
    return api.secrets.list(getSessionToken(), ctx.data.envId)
  })

export const setSecret = createServerFn({ method: 'POST' })
  .inputValidator((data: { envId: string; key: string; value: string }) => data)
  .handler(async (ctx) => {
    return api.secrets.set(getSessionToken(), ctx.data.envId, ctx.data.key, ctx.data.value)
  })

export const updateSecret = createServerFn({ method: 'POST' })
  .inputValidator((data: { envId: string; key: string; value: string }) => data)
  .handler(async (ctx) => {
    return api.secrets.update(getSessionToken(), ctx.data.envId, ctx.data.key, ctx.data.value)
  })

export const deleteSecret = createServerFn({ method: 'POST' })
  .inputValidator((data: { envId: string; key: string }) => data)
  .handler(async (ctx) => {
    return api.secrets.delete(getSessionToken(), ctx.data.envId, ctx.data.key)
  })

export const listMembers = createServerFn({ method: 'GET' })
  .inputValidator((data: { projectId: string }) => data)
  .handler(async (ctx) => {
    return api.members.list(getSessionToken(), ctx.data.projectId)
  })

export const queryAuditLog = createServerFn({ method: 'GET' })
  .inputValidator(
    (data: {
      projectId: string
      action?: string
      user_id?: string
      resource_type?: string
      since?: string
      until?: string
      limit?: number
    }) => data,
  )
  .handler(async (ctx) => {
    const { projectId, ...params } = ctx.data
    return api.auditLog.query(getSessionToken(), projectId, params)
  })

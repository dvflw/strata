const API_BASE = process.env['VITE_API_URL'] ?? 'http://localhost:8080'

export type Organization = {
  id: string
  name: string
  created_at: string
  updated_at: string
}

export type Project = {
  id: string
  org_id: string
  name: string
  created_at: string
  updated_at: string
}

export type Environment = {
  id: string
  project_id: string
  name: string
  created_at: string
}

export type Secret = {
  id: string
  environment_id: string
  key: string
  value: string
  version: number
  created_at: string
  updated_at: string
}

export type Membership = {
  id: string
  user_id: string
  project_id: string
  role_id: string
  role_name: string
  created_at: string
}

export type EnvironmentAccess = {
  id: string
  membership_id: string
  environment_id: string
  can_write: boolean
}

export type ServiceToken = {
  id: string
  environment_id: string
  label: string
  expires_at: string | null
  created_at: string
}

export type AuditEntry = {
  id: string
  user_id: string | null
  service_token_id: string | null
  action: string
  resource_type: string | null
  resource_id: string | null
  metadata: Record<string, string | number | boolean | null> | null
  ip_address: string
  created_at: string
}

type ApiEnvelope<T> = { data: T }

type ApiError = { error: { code: string; message: string } }

export class ApiRequestError extends Error {
  constructor(
    public readonly status: number,
    public readonly code: string,
    message: string,
  ) {
    super(message)
    this.name = 'ApiRequestError'
  }
}

export async function apiFetch<T>(
  path: string,
  sessionToken: string,
  options: RequestInit = {},
): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${sessionToken}`,
      ...options.headers,
    },
  })

  if (res.status === 204) {
    return undefined as T
  }

  const json = (await res.json()) as ApiEnvelope<T> | ApiError

  if (!res.ok) {
    const err = json as ApiError
    throw new ApiRequestError(res.status, err.error.code, err.error.message)
  }

  return (json as ApiEnvelope<T>).data
}

export const api = {
  orgs: {
    list: (token: string) => apiFetch<Organization[]>('/orgs', token),
    create: (token: string, name: string) =>
      apiFetch<Organization>('/orgs', token, {
        method: 'POST',
        body: JSON.stringify({ name }),
      }),
  },

  projects: {
    list: (token: string, orgId: string) =>
      apiFetch<Project[]>(`/orgs/${orgId}/projects`, token),
    create: (token: string, orgId: string, name: string) =>
      apiFetch<Project>(`/orgs/${orgId}/projects`, token, {
        method: 'POST',
        body: JSON.stringify({ name }),
      }),
    get: (token: string, id: string) =>
      apiFetch<Project>(`/projects/${id}`, token),
    update: (token: string, id: string, name: string) =>
      apiFetch<Project>(`/projects/${id}`, token, {
        method: 'PUT',
        body: JSON.stringify({ name }),
      }),
    delete: (token: string, id: string) =>
      apiFetch<void>(`/projects/${id}`, token, { method: 'DELETE' }),
  },

  environments: {
    list: (token: string, projectId: string) =>
      apiFetch<Environment[]>(`/projects/${projectId}/environments`, token),
    create: (token: string, projectId: string, name: string) =>
      apiFetch<Environment>(`/projects/${projectId}/environments`, token, {
        method: 'POST',
        body: JSON.stringify({ name }),
      }),
    update: (token: string, envId: string, name: string) =>
      apiFetch<Environment>(`/environments/${envId}`, token, {
        method: 'PUT',
        body: JSON.stringify({ name }),
      }),
    delete: (token: string, envId: string) =>
      apiFetch<void>(`/environments/${envId}`, token, { method: 'DELETE' }),
  },

  secrets: {
    list: (token: string, envId: string) =>
      apiFetch<Secret[]>(`/environments/${envId}/secrets`, token),
    set: (token: string, envId: string, key: string, value: string) =>
      apiFetch<Secret>(`/environments/${envId}/secrets`, token, {
        method: 'POST',
        body: JSON.stringify({ key, value }),
      }),
    update: (token: string, envId: string, key: string, value: string) =>
      apiFetch<Secret>(`/environments/${envId}/secrets/${key}`, token, {
        method: 'PUT',
        body: JSON.stringify({ value }),
      }),
    delete: (token: string, envId: string, key: string) =>
      apiFetch<void>(`/environments/${envId}/secrets/${key}`, token, {
        method: 'DELETE',
      }),
  },

  members: {
    list: (token: string, projectId: string) =>
      apiFetch<Membership[]>(`/projects/${projectId}/members`, token),
    add: (token: string, projectId: string, userId: string, roleId: string) =>
      apiFetch<Membership>(`/projects/${projectId}/members`, token, {
        method: 'POST',
        body: JSON.stringify({ user_id: userId, role_id: roleId }),
      }),
    remove: (token: string, projectId: string, userId: string) =>
      apiFetch<void>(`/projects/${projectId}/members/${userId}`, token, {
        method: 'DELETE',
      }),
  },

  auditLog: {
    query: (
      token: string,
      projectId: string,
      params: {
        action?: string
        user_id?: string
        resource_type?: string
        since?: string
        until?: string
        limit?: number
      } = {},
    ) => {
      const qs = new URLSearchParams()
      if (params.action) qs.set('action', params.action)
      if (params.user_id) qs.set('user_id', params.user_id)
      if (params.resource_type) qs.set('resource_type', params.resource_type)
      if (params.since) qs.set('since', params.since)
      if (params.until) qs.set('until', params.until)
      if (params.limit !== undefined) qs.set('limit', String(params.limit))
      const q = qs.toString()
      return apiFetch<AuditEntry[]>(
        `/projects/${projectId}/audit-log${q ? `?${q}` : ''}`,
        token,
      )
    },
  },
}

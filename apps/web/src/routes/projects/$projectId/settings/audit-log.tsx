import { createFileRoute } from '@tanstack/react-router'
import { useState } from 'react'
import { queryAuditLog } from '~/lib/server-fns'
import type { AuditEntry } from '~/lib/api'

export const Route = createFileRoute('/projects/$projectId/settings/audit-log')({
  loader: async ({ params }) => {
    return queryAuditLog({ data: { projectId: params.projectId, limit: 50 } })
  },
  component: AuditLogPage,
})

function AuditLogPage() {
  const { projectId } = Route.useParams()
  const initial = Route.useLoaderData()
  const [entries, setEntries] = useState<AuditEntry[]>(initial)
  const [actionFilter, setActionFilter] = useState('')
  const [resourceFilter, setResourceFilter] = useState('')
  const [loading, setLoading] = useState(false)

  async function applyFilters(e: React.FormEvent) {
    e.preventDefault()
    setLoading(true)
    try {
      const results = await queryAuditLog({
        data: {
          projectId,
          limit: 50,
          ...(actionFilter ? { action: actionFilter } : {}),
          ...(resourceFilter ? { resource_type: resourceFilter } : {}),
        },
      })
      setEntries(results as AuditEntry[])
    } finally {
      setLoading(false)
    }
  }

  return (
    <div>
      <div className="mb-4 flex items-center justify-between gap-4">
        <h2 className="text-lg font-semibold">Audit Log</h2>
      </div>

      <form onSubmit={applyFilters} className="mb-4 flex flex-wrap items-end gap-3">
        <div className="flex flex-col gap-1">
          <label htmlFor="action-filter" className="text-sm font-medium">
            Action
          </label>
          <input
            id="action-filter"
            type="text"
            value={actionFilter}
            onChange={(e) => setActionFilter(e.target.value)}
            className="rounded-sm border bg-background px-3 py-2 text-sm"
            placeholder="e.g. secret.set"
          />
        </div>
        <div className="flex flex-col gap-1">
          <label htmlFor="resource-filter" className="text-sm font-medium">
            Resource type
          </label>
          <input
            id="resource-filter"
            type="text"
            value={resourceFilter}
            onChange={(e) => setResourceFilter(e.target.value)}
            className="rounded-sm border bg-background px-3 py-2 text-sm"
            placeholder="e.g. secret"
          />
        </div>
        <button
          type="submit"
          disabled={loading}
          className="rounded-sm bg-primary px-4 py-2 text-sm font-medium text-primary-foreground disabled:opacity-50"
        >
          {loading ? 'Loading…' : 'Filter'}
        </button>
        {(actionFilter || resourceFilter) && (
          <button
            type="button"
            onClick={() => {
              setActionFilter('')
              setResourceFilter('')
            }}
            className="rounded-sm border px-4 py-2 text-sm hover:bg-accent"
          >
            Clear
          </button>
        )}
      </form>

      {entries.length === 0 ? (
        <div className="rounded-sm border bg-card p-6 shadow-sm text-center">
          <p className="text-muted-foreground">No audit entries found.</p>
        </div>
      ) : (
        <div className="rounded-sm border bg-card shadow-sm">
          <table className="w-full">
            <thead>
              <tr className="border-b">
                <th className="px-4 py-3 text-left text-sm font-medium text-muted-foreground">Time</th>
                <th className="px-4 py-3 text-left text-sm font-medium text-muted-foreground">Action</th>
                <th className="px-4 py-3 text-left text-sm font-medium text-muted-foreground">Resource</th>
                <th className="px-4 py-3 text-left text-sm font-medium text-muted-foreground">Actor</th>
                <th className="px-4 py-3 text-left text-sm font-medium text-muted-foreground">IP</th>
              </tr>
            </thead>
            <tbody>
              {entries.map((entry) => (
                <tr key={entry.id} className="border-b last:border-0">
                  <td className="px-4 py-3 text-xs text-muted-foreground">
                    {new Date(entry.created_at).toLocaleString()}
                  </td>
                  <td className="px-4 py-3 font-mono text-sm">{entry.action}</td>
                  <td className="px-4 py-3 text-sm text-muted-foreground">
                    {entry.resource_type
                      ? `${entry.resource_type}${entry.resource_id ? `:${entry.resource_id}` : ''}`
                      : '—'}
                  </td>
                  <td className="px-4 py-3 font-mono text-xs text-muted-foreground">
                    {entry.user_id ?? entry.service_token_id ?? '—'}
                  </td>
                  <td className="px-4 py-3 text-xs text-muted-foreground">{entry.ip_address}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}

import { createFileRoute } from '@tanstack/react-router'
import { useState } from 'react'
import { listMembers } from '~/lib/server-fns'
import { MemberRow } from '~/components/member-row'
import type { Membership } from '~/lib/api'

export const Route = createFileRoute('/projects/$projectId/settings/members')({
  loader: async ({ params }) => {
    return listMembers({ data: { projectId: params.projectId } })
  },
  component: MembersPage,
})

function MembersPage() {
  const { projectId } = Route.useParams()
  const initial = Route.useLoaderData()
  const [members, setMembers] = useState<Membership[]>(initial)

  async function handleRemove(userId: string) {
    const res = await fetch(`/api/projects/${projectId}/members/${userId}`, {
      method: 'DELETE',
    })
    if (res.ok || res.status === 204) {
      setMembers((prev) => prev.filter((m) => m.user_id !== userId))
    }
  }

  return (
    <div>
      <div className="mb-4 flex items-center justify-between gap-4">
        <h2 className="text-lg font-semibold">Members</h2>
        <button
          disabled
          title="Invite by email coming soon"
          className="rounded-sm border px-3 py-1.5 text-sm text-muted-foreground opacity-50"
        >
          Invite member
        </button>
      </div>

      {members.length === 0 ? (
        <div className="rounded-sm border bg-card p-6 shadow-sm text-center">
          <p className="text-muted-foreground">No members yet.</p>
        </div>
      ) : (
        <div className="rounded-sm border bg-card shadow-sm">
          <table className="w-full">
            <thead>
              <tr className="border-b">
                <th className="px-4 py-3 text-left text-sm font-medium text-muted-foreground">User ID</th>
                <th className="px-4 py-3 text-left text-sm font-medium text-muted-foreground">Role</th>
                <th className="px-4 py-3 text-left text-sm font-medium text-muted-foreground">Added</th>
                <th className="px-4 py-3 text-right text-sm font-medium text-muted-foreground">Actions</th>
              </tr>
            </thead>
            <tbody>
              {members.map((member) => (
                <MemberRow key={member.id} member={member} onRemove={handleRemove} />
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}

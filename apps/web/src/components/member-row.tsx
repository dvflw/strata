import type { Membership } from '~/lib/api'

type Props = {
  member: Membership
  onRemove: (userId: string) => Promise<void>
}

export function MemberRow({ member, onRemove }: Props) {
  async function handleRemove() {
    await onRemove(member.user_id)
  }

  return (
    <tr className="border-b last:border-0">
      <td className="py-3 pr-4 font-mono text-sm">{member.user_id}</td>
      <td className="py-3 pr-4">
        <span className="rounded-sm border px-2 py-0.5 text-xs font-medium">
          {member.role_name}
        </span>
      </td>
      <td className="py-3 text-sm text-muted-foreground">
        {new Date(member.created_at).toLocaleDateString()}
      </td>
      <td className="py-3">
        <div className="flex justify-end">
          <button
            onClick={handleRemove}
            className="rounded-sm border border-destructive px-2 py-1 text-xs text-destructive hover:bg-destructive/10"
          >
            Remove
          </button>
        </div>
      </td>
    </tr>
  )
}

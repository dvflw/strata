import { useState } from 'react'
import type { Secret } from '~/lib/api'

type Props = {
  secret: Secret
  onUpdate: (key: string, value: string) => Promise<void>
  onDelete: (key: string) => Promise<void>
}

export function SecretRow({ secret, onUpdate, onDelete }: Props) {
  const [revealed, setRevealed] = useState(false)
  const [editing, setEditing] = useState(false)
  const [value, setValue] = useState(secret.value)
  const [saving, setSaving] = useState(false)
  const [deleting, setDeleting] = useState(false)

  async function handleSave() {
    setSaving(true)
    try {
      await onUpdate(secret.key, value)
      setEditing(false)
    } finally {
      setSaving(false)
    }
  }

  async function handleDelete() {
    setDeleting(true)
    try {
      await onDelete(secret.key)
    } finally {
      setDeleting(false)
    }
  }

  return (
    <tr className="border-b last:border-0">
      <td className="py-3 pr-4 font-mono text-sm">{secret.key}</td>
      <td className="py-3 pr-4">
        {editing ? (
          <input
            type="text"
            value={value}
            onChange={(e) => setValue(e.target.value)}
            className="w-full rounded-sm border bg-background px-2 py-1 font-mono text-sm"
            autoFocus
          />
        ) : (
          <span className="font-mono text-sm">
            {revealed ? secret.value : '••••••••'}
          </span>
        )}
      </td>
      <td className="py-3 pr-4 text-sm text-muted-foreground">v{secret.version}</td>
      <td className="py-3">
        <div className="flex items-center justify-end gap-2">
          {!editing && (
            <button
              onClick={() => setRevealed((r) => !r)}
              className="rounded-sm border px-2 py-1 text-xs hover:bg-accent"
            >
              {revealed ? 'Hide' : 'Reveal'}
            </button>
          )}
          {editing ? (
            <>
              <button
                onClick={handleSave}
                disabled={saving}
                className="rounded-sm border bg-primary px-2 py-1 text-xs text-primary-foreground disabled:opacity-50"
              >
                {saving ? 'Saving…' : 'Save'}
              </button>
              <button
                onClick={() => {
                  setEditing(false)
                  setValue(secret.value)
                }}
                className="rounded-sm border px-2 py-1 text-xs hover:bg-accent"
              >
                Cancel
              </button>
            </>
          ) : (
            <button
              onClick={() => {
                setEditing(true)
                setRevealed(true)
              }}
              className="rounded-sm border px-2 py-1 text-xs hover:bg-accent"
            >
              Edit
            </button>
          )}
          <button
            onClick={handleDelete}
            disabled={deleting}
            className="rounded-sm border border-destructive px-2 py-1 text-xs text-destructive hover:bg-destructive/10 disabled:opacity-50"
          >
            {deleting ? '…' : 'Delete'}
          </button>
        </div>
      </td>
    </tr>
  )
}

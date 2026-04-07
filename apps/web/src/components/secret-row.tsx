import { useState } from 'react'
import { MoreHorizontal, Copy, Check, Eye, EyeOff } from 'lucide-react'
import type { Secret } from '~/lib/api'
import { Button } from '~/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '~/components/ui/dropdown-menu'

type Props = {
  secret: Secret
  onUpdate: (oldKey: string, newKey: string, value: string) => Promise<void>
  onDelete: (key: string) => Promise<void>
}

export function SecretRow({ secret, onUpdate, onDelete }: Props) {
  const [revealed, setRevealed] = useState(false)
  const [editing, setEditing] = useState(false)
  const [editKey, setEditKey] = useState(secret.key)
  const [value, setValue] = useState(secret.value)
  const [saving, setSaving] = useState(false)
  const [copied, setCopied] = useState(false)

  async function handleSave() {
    setSaving(true)
    try {
      await onUpdate(secret.key, editKey, value)
      setEditing(false)
    } finally {
      setSaving(false)
    }
  }

  async function handleCopy() {
    await navigator.clipboard.writeText(secret.value)
    setCopied(true)
    setTimeout(() => setCopied(false), 1500)
  }

  return (
    <tr className="border-b last:border-0">
      <td className="w-12 px-2 py-3 text-center text-xs text-muted-foreground tabular-nums">
        v{secret.version}
      </td>
      <td className="px-2 py-3">
        {editing ? (
          <input
            type="text"
            value={editKey}
            onChange={(e) => setEditKey(e.target.value)}
            className="w-full rounded-sm border bg-background px-2 py-1 font-mono text-sm"
            autoFocus
          />
        ) : (
          <span className="font-mono text-sm">{secret.key}</span>
        )}
      </td>
      <td className="min-w-0 px-2 py-3">
        {editing ? (
          <input
            type="text"
            value={value}
            onChange={(e) => setValue(e.target.value)}
            className="w-full rounded-sm border bg-background px-2 py-1 font-mono text-sm"
          />
        ) : (
          <div className="block max-w-full overflow-hidden font-mono text-sm">
            <span className="block truncate">{revealed ? secret.value : '••••••••'}</span>
          </div>
        )}
      </td>
      <td className="w-28 px-2 py-3">
        <div className="flex items-center justify-end gap-1">
          {editing ? (
            <>
              <Button size="sm" onClick={handleSave} disabled={saving}>
                {saving ? 'Saving…' : 'Save'}
              </Button>
              <Button
                size="sm"
                variant="ghost"
                onClick={() => {
                  setEditing(false)
                  setEditKey(secret.key)
                  setValue(secret.value)
                }}
              >
                Cancel
              </Button>
            </>
          ) : (
            <>
              <Button
                size="icon"
                variant="ghost"
                onClick={() => setRevealed((r) => !r)}
                aria-label={revealed ? 'Hide value' : 'Reveal value'}
                className="size-8"
              >
                {revealed ? <EyeOff className="size-4" /> : <Eye className="size-4" />}
              </Button>
              <Button
                size="icon"
                variant="ghost"
                onClick={handleCopy}
                aria-label="Copy value"
                className="size-8"
              >
                {copied ? (
                  <Check className="size-4 text-primary" />
                ) : (
                  <Copy className="size-4" />
                )}
              </Button>
              <DropdownMenu>
                <DropdownMenuTrigger asChild>
                  <Button size="icon" variant="ghost" aria-label="More actions" className="size-8">
                    <MoreHorizontal className="size-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem
                    onSelect={() => {
                      setEditing(true)
                      setRevealed(true)
                    }}
                  >
                    Edit
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    variant="destructive"
                    onSelect={() => onDelete(secret.key)}
                  >
                    Delete
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </>
          )}
        </div>
      </td>
    </tr>
  )
}

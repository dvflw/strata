import { createFileRoute } from '@tanstack/react-router'
import { useState } from 'react'
import { Plus, Copy, Check, Eye, EyeOff, MoreHorizontal } from 'lucide-react'
import {
  createColumnHelper,
  flexRender,
  getCoreRowModel,
  useReactTable,
  type Row,
  type RowData,
} from '@tanstack/react-table'

declare module '@tanstack/react-table' {
  // eslint-disable-next-line @typescript-eslint/no-unused-vars
  interface ColumnMeta<TData extends RowData, TValue> {
    cellClassName?: string
  }
}
import { listSecrets, setSecret, updateSecret, deleteSecret } from '~/lib/server-fns'
import type { Secret } from '~/lib/api'
import { Button } from '~/components/ui/button'
import { Input } from '~/components/ui/input'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '~/components/ui/table'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '~/components/ui/dropdown-menu'

export const Route = createFileRoute('/projects/$projectId/environments/$envId')({
  loader: async ({ params }) => {
    return listSecrets({ data: { envId: params.envId } })
  },
  component: SecretsPage,
})

type SecretRowActions = {
  onUpdate: (oldKey: string, newKey: string, value: string) => Promise<void>
  onDelete: (key: string) => Promise<void>
}

const columnHelper = createColumnHelper<Secret>()

const columns = [
  columnHelper.display({
    id: 'version',
    header: '',
    cell: ({ row }) => (
      <span className="text-xs text-muted-foreground tabular-nums">
        v{row.original.version}
      </span>
    ),
    meta: { cellClassName: 'w-12 text-center' },
  }),
  columnHelper.accessor('key', {
    header: 'Key',
    cell: ({ row, table }) => (
      <KeyCell row={row} meta={table.options.meta as SecretsTableMeta} />
    ),
    meta: { cellClassName: 'w-64' },
  }),
  columnHelper.accessor('value', {
    header: 'Value',
    cell: ({ row, table }) => (
      <ValueCell row={row} meta={table.options.meta as SecretsTableMeta} />
    ),
  }),
  columnHelper.display({
    id: 'actions',
    header: '',
    cell: ({ row, table }) => (
      <ActionsCell row={row} meta={table.options.meta as SecretsTableMeta} />
    ),
    meta: { cellClassName: 'w-28' },
  }),
]

type RowState = {
  editing: boolean
  revealed: boolean
  copied: boolean
  editKey: string
  editValue: string
  saving: boolean
}

type SecretsTableMeta = SecretRowActions & {
  rowStates: Record<string, RowState>
  updateRowState: (key: string, partial: Partial<RowState>) => void
  startEdit: (secret: Secret) => void
  cancelEdit: (key: string) => void
  saveEdit: (secret: Secret) => Promise<void>
  copyValue: (secret: Secret) => Promise<void>
}

function KeyCell({ row, meta }: { row: Row<Secret>; meta: SecretsTableMeta }) {
  const state = meta.rowStates[row.original.key]
  if (state.editing) {
    return (
      <Input
        type="text"
        value={state.editKey}
        onChange={(event) =>
          meta.updateRowState(row.original.key, { editKey: event.target.value })
        }
        className="font-mono"
      />
    )
  }
  return <span className="font-mono text-sm">{row.original.key}</span>
}

function ValueCell({ row, meta }: { row: Row<Secret>; meta: SecretsTableMeta }) {
  const state = meta.rowStates[row.original.key]
  if (state.editing) {
    return (
      <Input
        type="text"
        value={state.editValue}
        onChange={(event) =>
          meta.updateRowState(row.original.key, { editValue: event.target.value })
        }
        className="font-mono"
      />
    )
  }
  return (
    <div className="block max-w-full overflow-hidden font-mono text-sm">
      <span className="block truncate">
        {state.revealed ? row.original.value : '••••••••'}
      </span>
    </div>
  )
}

function ActionsCell({ row, meta }: { row: Row<Secret>; meta: SecretsTableMeta }) {
  const secret = row.original
  const state = meta.rowStates[secret.key]

  if (state.editing) {
    return (
      <div className="flex items-center justify-end gap-1">
        <Button size="sm" onClick={() => meta.saveEdit(secret)} disabled={state.saving}>
          {state.saving ? 'Saving…' : 'Save'}
        </Button>
        <Button size="sm" variant="ghost" onClick={() => meta.cancelEdit(secret.key)}>
          Cancel
        </Button>
      </div>
    )
  }

  return (
    <div className="flex items-center justify-end gap-1">
      <Button
        size="icon-sm"
        variant="ghost"
        onClick={() => meta.updateRowState(secret.key, { revealed: !state.revealed })}
        aria-label={state.revealed ? 'Hide value' : 'Reveal value'}
      >
        {state.revealed ? <EyeOff /> : <Eye />}
      </Button>
      <Button
        size="icon-sm"
        variant="ghost"
        onClick={() => meta.copyValue(secret)}
        aria-label="Copy value"
      >
        {state.copied ? <Check className="text-primary" /> : <Copy />}
      </Button>
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button size="icon-sm" variant="ghost" aria-label="More actions">
            <MoreHorizontal />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuItem onSelect={() => meta.startEdit(secret)}>Edit</DropdownMenuItem>
          <DropdownMenuItem
            variant="destructive"
            onSelect={() => meta.onDelete(secret.key)}
          >
            Delete
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  )
}

function SecretsPage() {
  const { envId } = Route.useParams()
  const initialSecrets = Route.useLoaderData()
  const [secrets, setSecrets] = useState<Secret[]>(initialSecrets)
  const [adding, setAdding] = useState(false)
  const [newKey, setNewKey] = useState('')
  const [newValue, setNewValue] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [rowStates, setRowStates] = useState<Record<string, RowState>>({})

  const defaultRowState = (secret: Secret): RowState => ({
    editing: false,
    revealed: false,
    copied: false,
    editKey: secret.key,
    editValue: secret.value,
    saving: false,
  })

  const effectiveRowStates: Record<string, RowState> = {}
  for (const secret of secrets) {
    effectiveRowStates[secret.key] = rowStates[secret.key] ?? defaultRowState(secret)
  }

  const updateRowState = (key: string, partial: Partial<RowState>) => {
    setRowStates((prev) => {
      const base = prev[key] ?? effectiveRowStates[key]
      return { ...prev, [key]: { ...base, ...partial } }
    })
  }

  const startEdit = (secret: Secret) => {
    updateRowState(secret.key, {
      editing: true,
      revealed: true,
      editKey: secret.key,
      editValue: secret.value,
    })
  }

  const cancelEdit = (key: string) => {
    updateRowState(key, { editing: false, editKey: key })
  }

  const saveEdit = async (secret: Secret) => {
    const state = effectiveRowStates[secret.key]
    const nextKey = state.editKey
    const nextValue = state.editValue
    updateRowState(secret.key, { saving: true })
    try {
      await handleUpdate(secret.key, nextKey, nextValue)
      updateRowState(nextKey, { editing: false, saving: false })
    } catch {
      updateRowState(secret.key, { saving: false })
    }
  }

  const copyValue = async (secret: Secret) => {
    await navigator.clipboard.writeText(secret.value)
    updateRowState(secret.key, { copied: true })
    setTimeout(() => updateRowState(secret.key, { copied: false }), 1500)
  }

  function parseDotEnv(text: string): Array<{ key: string; value: string }> {
    const entries: Array<{ key: string; value: string }> = []
    for (const line of text.split(/\r?\n/)) {
      const trimmed = line.trim()
      if (!trimmed || trimmed.startsWith('#')) continue
      const match = trimmed.match(/^(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.*)$/)
      if (!match) continue
      let value = match[2].trim()
      if (
        (value.startsWith('"') && value.endsWith('"')) ||
        (value.startsWith("'") && value.endsWith("'"))
      ) {
        value = value.slice(1, -1)
      }
      entries.push({ key: match[1], value })
    }
    return entries
  }

  async function upsertMany(entries: Array<{ key: string; value: string }>) {
    setSubmitting(true)
    setError(null)
    try {
      const results = await Promise.all(
        entries.map((entry) =>
          setSecret({ data: { envId, key: entry.key, value: entry.value } }),
        ),
      )
      setSecrets((prev) => {
        const next = [...prev]
        for (const secret of results) {
          const idx = next.findIndex((s) => s.key === secret.key)
          if (idx >= 0) next[idx] = secret
          else next.push(secret)
        }
        return next
      })
      setNewKey('')
      setNewValue('')
      setAdding(false)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to add secret')
    } finally {
      setSubmitting(false)
    }
  }

  async function handleAdd(event: React.FormEvent) {
    event.preventDefault()
    if (!newKey.trim()) return
    await upsertMany([{ key: newKey.trim(), value: newValue }])
  }

  function handleKeyPaste(event: React.ClipboardEvent<HTMLInputElement>) {
    const text = event.clipboardData.getData('text')
    if (!text.includes('=')) return
    const entries = parseDotEnv(text)
    if (entries.length === 0) return
    event.preventDefault()
    upsertMany(entries)
  }

  async function handleUpdate(oldKey: string, newKey: string, value: string) {
    if (oldKey !== newKey) {
      await deleteSecret({ data: { envId, key: oldKey } })
      const secret = await setSecret({ data: { envId, key: newKey, value } })
      setSecrets((prev) => prev.map((s) => (s.key === oldKey ? secret : s)))
    } else {
      const secret = await updateSecret({ data: { envId, key: oldKey, value } })
      setSecrets((prev) => prev.map((s) => (s.key === oldKey ? secret : s)))
    }
  }

  async function handleDelete(key: string) {
    await deleteSecret({ data: { envId, key } })
    setSecrets((prev) => prev.filter((s) => s.key !== key))
  }

  function copyAsDotEnv() {
    const text = secrets.map((s) => `${s.key}=${s.value}`).join('\n')
    navigator.clipboard.writeText(text)
  }

  const meta: SecretsTableMeta = {
    rowStates: effectiveRowStates,
    updateRowState,
    startEdit,
    cancelEdit,
    saveEdit,
    copyValue,
    onUpdate: handleUpdate,
    onDelete: handleDelete,
  }

  const table = useReactTable<Secret>({
    data: secrets,
    columns,
    getCoreRowModel: getCoreRowModel(),
    meta: meta as never,
  })

  return (
    <div>
      <div className="mb-4 flex items-center justify-between gap-4">
        <h2 className="text-lg font-semibold">Secrets</h2>
        <div className="flex gap-2">
          {secrets.length > 0 && (
            <Button variant="outline" onClick={copyAsDotEnv}>
              Copy as .env
            </Button>
          )}
          {!adding && (
            <Button variant="outline-primary" onClick={() => setAdding(true)}>
              <Plus />
              Add secret
            </Button>
          )}
        </div>
      </div>

      {adding && (
        <form
          onSubmit={handleAdd}
          className="mb-4 flex items-end gap-3 rounded-sm border bg-card p-4 shadow-sm"
        >
          <div className="flex flex-1 flex-col gap-1">
            <label htmlFor="secret-key" className="text-sm font-medium">
              Key
            </label>
            <Input
              id="secret-key"
              type="text"
              required
              autoFocus
              value={newKey}
              onChange={(event) => setNewKey(event.target.value)}
              onPaste={handleKeyPaste}
              className="font-mono"
              placeholder="DATABASE_URL (or paste .env)"
            />
          </div>
          <div className="flex flex-1 flex-col gap-1">
            <label htmlFor="secret-value" className="text-sm font-medium">
              Value
            </label>
            <Input
              id="secret-value"
              type="text"
              value={newValue}
              onChange={(event) => setNewValue(event.target.value)}
              className="font-mono"
              placeholder="postgres://..."
            />
          </div>
          {error && <p className="text-sm text-destructive">{error}</p>}
          <div className="flex gap-2">
            <Button type="submit" disabled={submitting}>
              {submitting ? 'Adding…' : 'Add'}
            </Button>
            <Button
              type="button"
              variant="outline"
              onClick={() => {
                setAdding(false)
                setNewKey('')
                setNewValue('')
                setError(null)
              }}
            >
              Cancel
            </Button>
          </div>
        </form>
      )}

      {secrets.length === 0 && !adding ? (
        <div className="rounded-sm border bg-card p-6 text-center shadow-sm">
          <p className="text-muted-foreground">No secrets yet.</p>
        </div>
      ) : (
        <div className="rounded-sm border bg-card shadow-sm">
          <Table>
            <TableHeader>
              {table.getHeaderGroups().map((headerGroup) => (
                <TableRow key={headerGroup.id}>
                  {headerGroup.headers.map((header) => {
                    const meta = header.column.columnDef.meta as
                      | { cellClassName?: string }
                      | undefined
                    return (
                      <TableHead key={header.id} className={meta?.cellClassName}>
                        {flexRender(
                          header.column.columnDef.header,
                          header.getContext(),
                        )}
                      </TableHead>
                    )
                  })}
                </TableRow>
              ))}
            </TableHeader>
            <TableBody>
              {table.getRowModel().rows.map((row) => (
                <TableRow key={row.id}>
                  {row.getVisibleCells().map((cell) => {
                    const meta = cell.column.columnDef.meta as
                      | { cellClassName?: string }
                      | undefined
                    return (
                      <TableCell key={cell.id} className={meta?.cellClassName}>
                        {flexRender(cell.column.columnDef.cell, cell.getContext())}
                      </TableCell>
                    )
                  })}
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </div>
      )}
    </div>
  )
}

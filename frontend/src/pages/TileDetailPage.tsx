import { useState, useRef, useEffect } from 'react'
import { useParams, Link } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { tilesApi, TileClassification, TileStatus } from '../api/tiles'
import { notesApi } from '../api/notes'
import { referencesApi, Reference } from '../api/references'
import { tasksApi, TaskPriority } from '../api/tasks'
import { codingApi, CodingDifficulty, CodingStatus, CodingQuestion } from '../api/coding'
import { attachmentsApi } from '../api/attachments'
import { Layout } from '../components/Layout'
import { TiptapEditor } from '../components/TiptapEditor'
import { TaskItem } from '../components/TaskItem'
import { CodingQuestionCard } from '../components/CodingQuestionCard'

const TABS = ['Overview', 'Notes', 'References', 'Coding', 'Tasks', 'Files'] as const
type Tab = typeof TABS[number]

const classifications: TileClassification[] = ['general', 'coding', 'resource', 'revision', 'project']
const statuses: TileStatus[] = ['not_started', 'in_progress', 'completed', 'needs_revision']

function labelify(s: string) { return s.replace(/_/g, ' ') }

// ── Overview Tab ──────────────────────────────────────────────────────────────
// All fields are always editable inline — no separate edit mode.
// Selects auto-save on change; description saves on blur.

function OverviewTab({ wsId, tileId }: { wsId: string; tileId: string }) {
  const qc = useQueryClient()
  const [form, setForm] = useState({
    title: '',
    description: '',
    classification: 'general' as TileClassification,
    status: 'not_started' as TileStatus,
  })
  const [initialized, setInitialized] = useState(false)

  const { data: tile, isLoading } = useQuery({
    queryKey: ['tile', wsId, tileId],
    queryFn: () => tilesApi.get(wsId, tileId),
  })

  useEffect(() => {
    if (tile && !initialized) {
      setForm({ title: tile.title, description: tile.description, classification: tile.classification, status: tile.status })
      setInitialized(true)
    }
  }, [tile, initialized])

  const updateMutation = useMutation({
    mutationFn: (data: typeof form) => tilesApi.update(wsId, tileId, data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['tile', wsId, tileId] }),
  })

  const save = (overrides?: Partial<typeof form>) => {
    const data = overrides ? { ...form, ...overrides } : form
    if (overrides) setForm(data)
    updateMutation.mutate(data)
  }

  if (isLoading) return <p className="text-gray-400 text-sm">Loading...</p>
  if (!tile) return <p className="text-red-500 text-sm">Not found.</p>

  return (
    <div className="bg-white border border-gray-200 rounded-xl p-6 space-y-4">
      {/* Title — inline editable, saves on blur or Enter */}
      <input
        value={form.title}
        onChange={(e) => setForm({ ...form, title: e.target.value })}
        onBlur={() => save()}
        onKeyDown={(e) => { if (e.key === 'Enter') (e.target as HTMLInputElement).blur() }}
        placeholder="Tile title"
        className="w-full text-xl font-bold text-gray-900 border border-transparent hover:border-gray-200 focus:border-indigo-300 rounded-lg px-2 py-1 focus:outline-none focus:ring-2 focus:ring-indigo-400 transition-colors placeholder-gray-300"
      />
      <div className="flex items-center gap-3 flex-wrap">
        <select
          value={form.classification}
          onChange={(e) => save({ classification: e.target.value as TileClassification })}
          className="text-xs border border-gray-200 rounded-lg px-3 py-1.5 bg-blue-50 text-blue-700 font-medium focus:outline-none focus:ring-2 focus:ring-indigo-400 cursor-pointer"
        >
          {classifications.map((c) => <option key={c} value={c}>{c}</option>)}
        </select>
        <select
          value={form.status}
          onChange={(e) => save({ status: e.target.value as TileStatus })}
          className="text-xs border border-gray-200 rounded-lg px-3 py-1.5 bg-gray-100 text-gray-700 focus:outline-none focus:ring-2 focus:ring-indigo-400 cursor-pointer"
        >
          {statuses.map((s) => <option key={s} value={s}>{labelify(s)}</option>)}
        </select>
        {updateMutation.isPending && <span className="text-xs text-gray-400">Saving…</span>}
      </div>
      <textarea
        value={form.description}
        onChange={(e) => setForm({ ...form, description: e.target.value })}
        onBlur={() => save()}
        rows={5}
        placeholder="Click here to add a description…"
        className="w-full border border-transparent hover:border-gray-200 focus:border-indigo-300 rounded-lg px-3 py-2 text-sm text-gray-700 focus:outline-none focus:ring-2 focus:ring-indigo-400 resize-none placeholder-gray-400 transition-colors"
      />
      <p className="text-xs text-gray-400">Updated {new Date(tile.updatedAt).toLocaleString()}</p>
    </div>
  )
}

// ── Notes Tab ─────────────────────────────────────────────────────────────────
// No title/description separation. Each note is a single Tiptap content area.

function notePreview(html: string): string {
  const stripped = html.replace(/<[^>]+>/g, '').trim()
  return stripped ? stripped.slice(0, 70) + (stripped.length > 70 ? '…' : '') : 'Empty note'
}

function NotesTab({ wsId, tileId }: { wsId: string; tileId: string }) {
  const qc = useQueryClient()
  const [quickNote, setQuickNote] = useState('')
  const [openId, setOpenId] = useState<string | null>(null)
  const [localContent, setLocalContent] = useState<Record<string, string>>({})
  const saveTimers = useRef<Record<string, ReturnType<typeof setTimeout>>>({})

  const { data: notes = [] } = useQuery({
    queryKey: ['notes', wsId, tileId],
    queryFn: () => notesApi.list(wsId, tileId),
  })

  const createMutation = useMutation({
    mutationFn: (content: string) => notesApi.create(wsId, tileId, { title: '', content }),
    onSuccess: (created) => {
      qc.invalidateQueries({ queryKey: ['notes', wsId, tileId] })
      setQuickNote('')
      setOpenId(created.id)
      setLocalContent((prev) => ({ ...prev, [created.id]: created.content }))
    },
  })

  const updateMutation = useMutation({
    mutationFn: ({ id, content }: { id: string; content: string }) =>
      notesApi.update(wsId, tileId, id, { title: '', content }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['notes', wsId, tileId] }),
  })

  const pinMutation = useMutation({
    mutationFn: (id: string) => notesApi.togglePin(wsId, tileId, id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['notes', wsId, tileId] }),
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => notesApi.delete(wsId, tileId, id),
    onSuccess: (_data, id) => {
      qc.invalidateQueries({ queryKey: ['notes', wsId, tileId] })
      if (openId === id) setOpenId(null)
    },
  })

  const handleContentChange = (id: string, content: string) => {
    setLocalContent((prev) => ({ ...prev, [id]: content }))
    if (saveTimers.current[id]) clearTimeout(saveTimers.current[id])
    saveTimers.current[id] = setTimeout(() => updateMutation.mutate({ id, content }), 1000)
  }

  const getContent = (note: { id: string; content: string }) =>
    localContent[note.id] ?? note.content

  useEffect(() => () => {
    Object.values(saveTimers.current).forEach(clearTimeout)
  }, [])

  return (
    <div className="space-y-3">
      <div className="relative">
        <input
          value={quickNote}
          onChange={(e) => setQuickNote(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === 'Enter') {
              e.preventDefault()
              const content = quickNote.trim() ? `<p>${quickNote.trim()}</p>` : ''
              createMutation.mutate(content)
            }
          }}
          placeholder="New note — press Enter to create"
          className="w-full border border-gray-200 rounded-xl px-4 py-3 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-400 bg-white placeholder-gray-400"
        />
        {createMutation.isPending && <span className="absolute right-4 top-1/2 -translate-y-1/2 text-xs text-gray-400">Creating…</span>}
      </div>

      {notes.map((note) => {
        const isOpen = openId === note.id
        return (
          <div key={note.id} className="bg-white border border-gray-200 rounded-xl overflow-hidden">
            <div
              className="flex items-center gap-2 px-4 py-3 cursor-pointer hover:bg-gray-50 transition-colors"
              onClick={() => setOpenId(isOpen ? null : note.id)}
            >
              {note.pinned && <span className="text-yellow-500 text-xs shrink-0">📌</span>}
              <span className="flex-1 text-sm text-gray-700 truncate">{notePreview(getContent(note))}</span>
              <div
                className="flex items-center gap-2 shrink-0 ml-2"
                onClick={(e) => e.stopPropagation()}
              >
                <button
                  onClick={() => pinMutation.mutate(note.id)}
                  className="text-xs text-gray-400 hover:text-yellow-600"
                >
                  {note.pinned ? 'Unpin' : 'Pin'}
                </button>
                <button
                  onClick={() => deleteMutation.mutate(note.id)}
                  className="text-xs text-gray-300 hover:text-red-500"
                >
                  ✕
                </button>
              </div>
              <span className="text-gray-400 text-xs ml-1">{isOpen ? '▾' : '▸'}</span>
            </div>
            {isOpen && (
              <div className="border-t border-gray-100 p-4">
                <TiptapEditor
                  content={getContent(note)}
                  onChange={(c) => handleContentChange(note.id, c)}
                />
                <p className="text-xs text-gray-400 mt-2">{new Date(note.updatedAt).toLocaleString()}</p>
              </div>
            )}
          </div>
        )
      })}

      {notes.length === 0 && (
        <div className="text-center py-8 text-gray-400">
          <p className="text-sm">Type above and press Enter to create your first note.</p>
        </div>
      )}
    </div>
  )
}

// ── References Tab ────────────────────────────────────────────────────────────
// Fix: pass full ref object when toggling Important/Reviewed so other fields aren't lost.

function ReferencesTab({ wsId, tileId }: { wsId: string; tileId: string }) {
  const qc = useQueryClient()
  const [quickUrl, setQuickUrl] = useState('')

  const { data: refs = [] } = useQuery({
    queryKey: ['references', wsId, tileId],
    queryFn: () => referencesApi.list(wsId, tileId),
  })

  const createMutation = useMutation({
    mutationFn: (url: string) => referencesApi.create(wsId, tileId, { url, title: '', description: '', source: '' }),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['references', wsId, tileId] }); setQuickUrl('') },
  })

  const updateMutation = useMutation({
    mutationFn: (ref: Reference) =>
      referencesApi.update(wsId, tileId, ref.id, {
        url: ref.url, title: ref.title, description: ref.description,
        source: ref.source, important: ref.important, reviewed: ref.reviewed,
      }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['references', wsId, tileId] }),
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => referencesApi.delete(wsId, tileId, id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['references', wsId, tileId] }),
  })

  return (
    <div className="space-y-4">
      <div className="relative">
        <input
          value={quickUrl}
          onChange={(e) => setQuickUrl(e.target.value)}
          onKeyDown={(e) => { if (e.key === 'Enter') { e.preventDefault(); if (quickUrl.trim()) createMutation.mutate(quickUrl.trim()) } }}
          placeholder="Paste a URL and press Enter to add"
          className="w-full border border-gray-200 rounded-xl px-4 py-3 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-400 bg-white placeholder-gray-400"
        />
        {createMutation.isPending && <span className="absolute right-4 top-1/2 -translate-y-1/2 text-xs text-gray-400">Adding…</span>}
      </div>

      {refs.map((ref) => (
        <div key={ref.id} className="bg-white border border-gray-200 rounded-xl p-4">
          <div className="flex items-start justify-between">
            <div className="flex-1 min-w-0">
              <a href={ref.url} target="_blank" rel="noopener noreferrer" className="text-sm font-medium text-indigo-600 hover:underline truncate block">
                {ref.title || ref.url}
              </a>
              {ref.description && <p className="text-sm text-gray-600 mt-1">{ref.description}</p>}
              <div className="flex items-center gap-3 mt-2">
                {ref.source && <span className="text-xs text-gray-400">{ref.source}</span>}
                <label className="flex items-center gap-1 cursor-pointer select-none">
                  <input
                    type="checkbox"
                    checked={ref.important}
                    onChange={() => updateMutation.mutate({ ...ref, important: !ref.important })}
                    className="w-3 h-3"
                  />
                  <span className="text-xs text-gray-500">Important</span>
                </label>
                <label className="flex items-center gap-1 cursor-pointer select-none">
                  <input
                    type="checkbox"
                    checked={ref.reviewed}
                    onChange={() => updateMutation.mutate({ ...ref, reviewed: !ref.reviewed })}
                    className="w-3 h-3"
                  />
                  <span className="text-xs text-gray-500">Reviewed</span>
                </label>
              </div>
            </div>
            <button onClick={() => deleteMutation.mutate(ref.id)} className="text-xs text-gray-300 hover:text-red-500 ml-3">✕</button>
          </div>
        </div>
      ))}

      {refs.length === 0 && (
        <div className="text-center py-8 text-gray-400"><p className="text-sm">Paste a URL above and press Enter to add your first reference.</p></div>
      )}
    </div>
  )
}

// ── Tasks Tab ─────────────────────────────────────────────────────────────────

function TasksTab({ wsId, tileId }: { wsId: string; tileId: string }) {
  const qc = useQueryClient()
  const [quickTask, setQuickTask] = useState('')
  const [filter, setFilter] = useState<'all' | 'pending' | 'done'>('all')

  const { data: tasks = [] } = useQuery({
    queryKey: ['tasks', wsId, tileId],
    queryFn: () => tasksApi.list(wsId, tileId),
  })

  const createMutation = useMutation({
    mutationFn: (title: string) => tasksApi.create(wsId, tileId, { title, description: '', priority: 'medium' as TaskPriority, dueDate: '' }),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['tasks', wsId, tileId] }); setQuickTask('') },
  })

  const toggleMutation = useMutation({
    mutationFn: (id: string) => tasksApi.toggle(wsId, tileId, id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['tasks', wsId, tileId] }),
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => tasksApi.delete(wsId, tileId, id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['tasks', wsId, tileId] }),
  })

  const done = tasks.filter((t) => t.done)
  const pending = tasks.filter((t) => !t.done)
  const filtered = filter === 'all' ? tasks : filter === 'pending' ? pending : done

  return (
    <div className="space-y-4">
      {tasks.length > 0 && (
        <div>
          <div className="w-full bg-gray-200 rounded-full h-1.5">
            <div className="bg-indigo-600 h-1.5 rounded-full transition-all" style={{ width: `${(done.length / tasks.length) * 100}%` }} />
          </div>
          <p className="text-xs text-gray-400 mt-1">{done.length}/{tasks.length} completed</p>
        </div>
      )}

      <div className="flex items-center gap-3">
        <div className="flex border border-gray-200 rounded-lg overflow-hidden text-xs shrink-0">
          {(['all', 'pending', 'done'] as const).map((f) => (
            <button key={f} onClick={() => setFilter(f)} className={`px-3 py-1.5 capitalize ${filter === f ? 'bg-indigo-600 text-white' : 'text-gray-500 hover:bg-gray-50'}`}>{f}</button>
          ))}
        </div>
        <div className="relative flex-1">
          <input
            value={quickTask}
            onChange={(e) => setQuickTask(e.target.value)}
            onKeyDown={(e) => { if (e.key === 'Enter') { e.preventDefault(); if (quickTask.trim()) createMutation.mutate(quickTask.trim()) } }}
            placeholder="Add a task — press Enter"
            className="w-full border border-gray-200 rounded-lg px-3 py-1.5 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-400 placeholder-gray-400"
          />
        </div>
      </div>

      <div className="bg-white border border-gray-200 rounded-xl divide-y divide-gray-100">
        {filtered.map((task) => (
          <div key={task.id} className="px-4">
            <TaskItem task={task} onToggle={() => toggleMutation.mutate(task.id)} onDelete={() => deleteMutation.mutate(task.id)} />
          </div>
        ))}
        {filtered.length === 0 && (
          <p className="px-4 py-8 text-center text-sm text-gray-400">{tasks.length === 0 ? 'Type a task above and press Enter.' : 'No tasks match this filter.'}</p>
        )}
      </div>
    </div>
  )
}

// ── Coding Tab ────────────────────────────────────────────────────────────────

function CodingTab({ wsId, tileId }: { wsId: string; tileId: string }) {
  const qc = useQueryClient()
  const [quickTitle, setQuickTitle] = useState('')
  const [filterDiff, setFilterDiff] = useState<CodingDifficulty | 'all'>('all')
  const [filterStatus, setFilterStatus] = useState<CodingStatus | 'all'>('all')

  const { data: questions = [] } = useQuery({
    queryKey: ['coding', wsId, tileId],
    queryFn: () => codingApi.list(wsId, tileId),
  })

  const createMutation = useMutation({
    mutationFn: (title: string) => codingApi.create(wsId, tileId, { title, difficulty: 'medium' as CodingDifficulty, language: 'go', source: '' }),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['coding', wsId, tileId] }); setQuickTitle('') },
  })

  const updateMutation = useMutation({
    mutationFn: ({ id, ...data }: { id: string } & Partial<CodingQuestion>) =>
      codingApi.update(wsId, tileId, id, data),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['coding', wsId, tileId] }),
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => codingApi.delete(wsId, tileId, id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['coding', wsId, tileId] }),
  })

  const filtered = questions.filter((q) =>
    (filterDiff === 'all' || q.difficulty === filterDiff) &&
    (filterStatus === 'all' || q.status === filterStatus)
  )

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap gap-2 items-center">
        <select value={filterDiff} onChange={(e) => setFilterDiff(e.target.value as CodingDifficulty | 'all')} className="text-xs border border-gray-200 rounded px-2 py-1.5 shrink-0">
          <option value="all">All difficulties</option>
          <option value="easy">Easy</option>
          <option value="medium">Medium</option>
          <option value="hard">Hard</option>
        </select>
        <select value={filterStatus} onChange={(e) => setFilterStatus(e.target.value as CodingStatus | 'all')} className="text-xs border border-gray-200 rounded px-2 py-1.5 shrink-0">
          <option value="all">All statuses</option>
          <option value="not_started">Not Started</option>
          <option value="in_progress">In Progress</option>
          <option value="solved">Solved</option>
          <option value="needs_revision">Needs Revision</option>
        </select>
        <div className="relative flex-1 min-w-48">
          <input
            value={quickTitle}
            onChange={(e) => setQuickTitle(e.target.value)}
            onKeyDown={(e) => { if (e.key === 'Enter') { e.preventDefault(); if (quickTitle.trim()) createMutation.mutate(quickTitle.trim()) } }}
            placeholder="Question title — press Enter to add"
            className="w-full border border-gray-200 rounded-lg px-3 py-1.5 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-400 placeholder-gray-400"
          />
        </div>
      </div>

      <div className="space-y-3">
        {filtered.map((q) => (
          <CodingQuestionCard
            key={q.id}
            question={q}
            onStatusChange={(status) => updateMutation.mutate({ id: q.id, status })}
            onUpdate={(data) => updateMutation.mutate({ id: q.id, ...data })}
            onDelete={() => deleteMutation.mutate(q.id)}
          />
        ))}
        {filtered.length === 0 && (
          <div className="text-center py-8 text-gray-400"><p className="text-sm">{questions.length === 0 ? 'Type a question title above and press Enter.' : 'No questions match this filter.'}</p></div>
        )}
      </div>
    </div>
  )
}

// ── Files Tab ─────────────────────────────────────────────────────────────────

function FilesTab({ wsId, tileId }: { wsId: string; tileId: string }) {
  const qc = useQueryClient()
  const [dragging, setDragging] = useState(false)
  const [uploading, setUploading] = useState(false)
  const fileInputRef = useRef<HTMLInputElement>(null)

  const { data: attachments = [] } = useQuery({
    queryKey: ['attachments', wsId, tileId],
    queryFn: () => attachmentsApi.list(wsId, tileId),
  })

  const deleteMutation = useMutation({
    mutationFn: (id: string) => attachmentsApi.delete(wsId, tileId, id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['attachments', wsId, tileId] }),
  })

  const uploadFile = async (file: File) => {
    setUploading(true)
    try {
      await attachmentsApi.upload(wsId, tileId, file)
      qc.invalidateQueries({ queryKey: ['attachments', wsId, tileId] })
    } finally {
      setUploading(false)
    }
  }

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault()
    setDragging(false)
    const files = Array.from(e.dataTransfer.files)
    files.forEach(uploadFile)
  }

  const formatSize = (bytes: number) => {
    if (bytes < 1024) return `${bytes} B`
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
    return `${(bytes / 1024 / 1024).toFixed(1)} MB`
  }

  return (
    <div className="space-y-4">
      <div className="flex justify-between items-center">
        <h3 className="font-medium text-gray-700">Files ({attachments.length})</h3>
        <button onClick={() => fileInputRef.current?.click()} className="text-sm bg-indigo-600 hover:bg-indigo-700 text-white px-3 py-1.5 rounded-lg">Upload File</button>
      </div>
      <input ref={fileInputRef} type="file" className="hidden" multiple onChange={(e) => Array.from(e.target.files ?? []).forEach(uploadFile)} />

      <div
        onDragOver={(e) => { e.preventDefault(); setDragging(true) }}
        onDragLeave={() => setDragging(false)}
        onDrop={handleDrop}
        className={`border-2 border-dashed rounded-xl p-8 text-center transition-colors ${dragging ? 'border-indigo-400 bg-indigo-50' : 'border-gray-200'}`}
      >
        {uploading ? (
          <p className="text-sm text-gray-500">Uploading...</p>
        ) : (
          <p className="text-sm text-gray-400">Drop files here or <button onClick={() => fileInputRef.current?.click()} className="text-indigo-600 hover:underline">browse</button></p>
        )}
      </div>

      {attachments.length > 0 && (
        <div className="bg-white border border-gray-200 rounded-xl divide-y divide-gray-100">
          {attachments.map((a) => (
            <div key={a.id} className="flex items-center gap-3 px-4 py-3">
              <span className="text-2xl">{a.mimeType.startsWith('image/') ? '🖼️' : a.mimeType.includes('pdf') ? '📄' : '📎'}</span>
              <div className="flex-1 min-w-0">
                <p className="text-sm font-medium text-gray-800 truncate">{a.originalName}</p>
                <p className="text-xs text-gray-400">{formatSize(a.sizeBytes)} · {new Date(a.createdAt).toLocaleDateString()}</p>
              </div>
              <a
                href={attachmentsApi.downloadUrl(wsId, tileId, a.id)}
                download={a.originalName}
                className="text-xs text-indigo-600 hover:underline"
              >
                Download
              </a>
              <button onClick={() => deleteMutation.mutate(a.id)} className="text-xs text-gray-300 hover:text-red-500">✕</button>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

// ── Page ──────────────────────────────────────────────────────────────────────

export function TileDetailPage() {
  const { wsId, tileId } = useParams<{ wsId: string; tileId: string }>()
  const [activeTab, setActiveTab] = useState<Tab>('Overview')

  const { data: tile } = useQuery({
    queryKey: ['tile', wsId, tileId],
    queryFn: () => tilesApi.get(wsId!, tileId!),
    enabled: !!wsId && !!tileId,
  })

  if (!wsId || !tileId) return null

  return (
    <Layout>
      <div className="max-w-4xl">
        <div className="flex items-center gap-4 mb-6">
          <Link to={`/workspaces/${wsId}`} className="text-sm text-gray-500 hover:text-gray-700">← Workspace</Link>
          <h1 className="text-2xl font-bold text-gray-900 flex-1">{tile?.title ?? '...'}</h1>
        </div>

        <div className="flex border-b border-gray-200 mb-6 gap-1 overflow-x-auto">
          {TABS.map((tab) => (
            <button
              key={tab}
              onClick={() => setActiveTab(tab)}
              className={`px-4 py-2 text-sm font-medium border-b-2 whitespace-nowrap transition-colors ${
                activeTab === tab ? 'border-indigo-600 text-indigo-600' : 'border-transparent text-gray-500 hover:text-gray-700'
              }`}
            >
              {tab}
            </button>
          ))}
        </div>

        {activeTab === 'Overview' && <OverviewTab wsId={wsId} tileId={tileId} />}
        {activeTab === 'Notes' && <NotesTab wsId={wsId} tileId={tileId} />}
        {activeTab === 'References' && <ReferencesTab wsId={wsId} tileId={tileId} />}
        {activeTab === 'Tasks' && <TasksTab wsId={wsId} tileId={tileId} />}
        {activeTab === 'Coding' && <CodingTab wsId={wsId} tileId={tileId} />}
        {activeTab === 'Files' && <FilesTab wsId={wsId} tileId={tileId} />}
      </div>
    </Layout>
  )
}

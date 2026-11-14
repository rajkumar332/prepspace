import { useState } from 'react'
import { useParams, useNavigate, Link } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import {
  DndContext,
  closestCenter,
  PointerSensor,
  useSensor,
  useSensors,
  DragEndEvent,
} from '@dnd-kit/core'
import {
  SortableContext,
  useSortable,
  verticalListSortingStrategy,
} from '@dnd-kit/sortable'
import { CSS } from '@dnd-kit/utilities'
import { workspacesApi } from '../api/workspaces'
import { sectionsApi, Section } from '../api/sections'
import { tilesApi, Tile, TileClassification } from '../api/tiles'
import { Layout } from '../components/Layout'

function computePosition(before: number | undefined, after: number | undefined): number {
  if (before === undefined && after === undefined) return 1000
  if (before === undefined) return after! / 2
  if (after === undefined) return before + 1000
  return (before + after) / 2
}

const classificationColors: Record<TileClassification, string> = {
  general: 'bg-gray-100 text-gray-700',
  coding: 'bg-blue-100 text-blue-700',
  resource: 'bg-green-100 text-green-700',
  revision: 'bg-yellow-100 text-yellow-700',
  project: 'bg-purple-100 text-purple-700',
}

const statusColors: Record<string, string> = {
  not_started: 'bg-gray-100 text-gray-500',
  in_progress: 'bg-blue-100 text-blue-600',
  completed: 'bg-green-100 text-green-600',
  needs_revision: 'bg-orange-100 text-orange-600',
}

function statusLabel(s: string) {
  return s.replace(/_/g, ' ')
}

interface TileCardProps {
  tile: Tile
  wsId: string
  onDelete: () => void
}

function TileCard({ tile, wsId, onDelete }: TileCardProps) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({ id: tile.id })
  const style = {
    transform: CSS.Transform.toString(transform),
    transition,
    opacity: isDragging ? 0.5 : 1,
  }

  return (
    <div
      ref={setNodeRef}
      style={style}
      className="bg-white border border-gray-200 rounded-lg p-3 flex items-start gap-2 group hover:border-gray-300 transition-colors"
    >
      <button
        {...attributes}
        {...listeners}
        className="mt-0.5 text-gray-300 hover:text-gray-500 cursor-grab active:cursor-grabbing text-lg leading-none"
        title="Drag to reorder"
      >
        ⠿
      </button>
      <Link
        to={`/workspaces/${wsId}/tiles/${tile.id}`}
        className="flex-1 min-w-0"
      >
        <p className="text-sm font-medium text-gray-900 truncate">{tile.title}</p>
        {tile.description && (
          <p className="text-xs text-gray-500 mt-0.5 line-clamp-2">{tile.description}</p>
        )}
        <div className="flex gap-1.5 mt-1.5 flex-wrap">
          <span className={`text-xs px-1.5 py-0.5 rounded font-medium ${classificationColors[tile.classification]}`}>
            {tile.classification}
          </span>
          <span className={`text-xs px-1.5 py-0.5 rounded ${statusColors[tile.status]}`}>
            {statusLabel(tile.status)}
          </span>
        </div>
      </Link>
      <button
        onClick={onDelete}
        className="opacity-0 group-hover:opacity-100 text-red-400 hover:text-red-600 text-xs px-1 transition-opacity"
        title="Delete tile"
      >
        ✕
      </button>
    </div>
  )
}

interface AddTileFormProps {
  wsId: string
  sectionId?: string | null
  onDone: () => void
}

function AddTileForm({ wsId, sectionId, onDone }: AddTileFormProps) {
  const [title, setTitle] = useState('')
  const qc = useQueryClient()
  const mutation = useMutation({
    mutationFn: () => tilesApi.create(wsId, { title: title.trim(), sectionId: sectionId ?? null }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['tiles', wsId] })
      setTitle('')
      onDone()
    },
  })

  return (
    <div className="flex gap-2 mt-2 items-center">
      <div className="relative flex-1">
        <input
          autoFocus
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          onKeyDown={(e) => { if (e.key === 'Enter') { e.preventDefault(); if (title.trim()) mutation.mutate() } if (e.key === 'Escape') onDone() }}
          placeholder="Tile title — press Enter to add"
          className="w-full border border-gray-300 rounded px-2 py-1 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500"
        />
      </div>
      <button type="button" onClick={onDone} className="text-xs text-gray-400 hover:text-gray-600 px-1">
        Cancel
      </button>
    </div>
  )
}

interface SectionBlockProps {
  section: Section
  tiles: Tile[]
  wsId: string
  onDeleteSection: () => void
  onDeleteTile: (id: string) => void
}

function SectionBlock({ section, tiles, wsId, onDeleteSection, onDeleteTile }: SectionBlockProps) {
  const [collapsed, setCollapsed] = useState(section.collapsed)
  const [editing, setEditing] = useState(false)
  const [nameVal, setNameVal] = useState(section.name)
  const [addingTile, setAddingTile] = useState(false)
  const qc = useQueryClient()

  const updateMutation = useMutation({
    mutationFn: (data: { name: string; collapsed: boolean }) =>
      sectionsApi.update(wsId, section.id, data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['sections', wsId] })
      setEditing(false)
    },
  })

  const tileIds = tiles.map((t) => t.id)

  return (
    <div className="mb-4">
      <div className="flex items-center gap-2 mb-2 group">
        <button
          onClick={() => {
            const next = !collapsed
            setCollapsed(next)
            sectionsApi.update(wsId, section.id, { name: section.name, collapsed: next })
          }}
          className="text-gray-400 hover:text-gray-600 text-sm w-4"
        >
          {collapsed ? '▶' : '▼'}
        </button>
        {editing ? (
          <form
            onSubmit={(e) => {
              e.preventDefault()
              updateMutation.mutate({ name: nameVal.trim() || section.name, collapsed })
            }}
            className="flex gap-2 flex-1"
          >
            <input
              autoFocus
              value={nameVal}
              onChange={(e) => setNameVal(e.target.value)}
              className="border border-gray-300 rounded px-2 py-0.5 text-sm flex-1 focus:outline-none focus:ring-2 focus:ring-indigo-500"
            />
            <button type="submit" className="text-sm text-indigo-600 font-medium">Save</button>
            <button type="button" onClick={() => setEditing(false)} className="text-sm text-gray-500">Cancel</button>
          </form>
        ) : (
          <>
            <span className="font-medium text-gray-800 text-sm">{section.name}</span>
            <span className="text-xs text-gray-400">{tiles.length}</span>
            <button
              onClick={() => setEditing(true)}
              className="opacity-0 group-hover:opacity-100 text-gray-400 hover:text-gray-600 text-xs transition-opacity"
              title="Rename section"
            >
              ✎
            </button>
            <button
              onClick={onDeleteSection}
              className="opacity-0 group-hover:opacity-100 text-red-400 hover:text-red-600 text-xs ml-auto transition-opacity"
              title="Delete section"
            >
              ✕
            </button>
          </>
        )}
      </div>

      {!collapsed && (
        <div className="pl-6 space-y-2">
          <SortableContext items={tileIds} strategy={verticalListSortingStrategy}>
            {tiles.map((tile) => (
              <TileCard
                key={tile.id}
                tile={tile}
                wsId={wsId}
                onDelete={() => onDeleteTile(tile.id)}
              />
            ))}
          </SortableContext>
          {addingTile ? (
            <AddTileForm wsId={wsId} sectionId={section.id} onDone={() => setAddingTile(false)} />
          ) : (
            <button
              onClick={() => setAddingTile(true)}
              className="text-sm text-gray-400 hover:text-indigo-600 transition-colors"
            >
              + Add tile
            </button>
          )}
        </div>
      )}
    </div>
  )
}

export function WorkspacePage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const qc = useQueryClient()
  const [addingSection, setAddingSection] = useState(false)
  const [sectionName, setSectionName] = useState('')
  const [addingUngrouped, setAddingUngrouped] = useState(false)

  const sensors = useSensors(useSensor(PointerSensor, { activationConstraint: { distance: 5 } }))

  const { data: workspace, isLoading: wsLoading } = useQuery({
    queryKey: ['workspace', id],
    queryFn: () => workspacesApi.get(id!),
    enabled: !!id,
  })

  const { data: sections = [] } = useQuery({
    queryKey: ['sections', id],
    queryFn: () => sectionsApi.list(id!),
    enabled: !!id,
  })

  const { data: tiles = [] } = useQuery({
    queryKey: ['tiles', id],
    queryFn: () => tilesApi.list(id!),
    enabled: !!id,
  })

  const createSectionMutation = useMutation({
    mutationFn: () => sectionsApi.create(id!, sectionName.trim()),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['sections', id] })
      setSectionName('')
      setAddingSection(false)
    },
  })

  const deleteSectionMutation = useMutation({
    mutationFn: (sectionId: string) => sectionsApi.delete(id!, sectionId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['sections', id] })
      qc.invalidateQueries({ queryKey: ['tiles', id] })
    },
  })

  const deleteTileMutation = useMutation({
    mutationFn: (tileId: string) => tilesApi.delete(id!, tileId),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['tiles', id] }),
  })

  const deleteWorkspaceMutation = useMutation({
    mutationFn: () => workspacesApi.delete(id!),
    onSuccess: () => navigate('/dashboard'),
  })

  function handleDragEnd(event: DragEndEvent) {
    const { active, over } = event
    if (!over || active.id === over.id) return

    const allTiles = [...tiles]
    const activeIndex = allTiles.findIndex((t) => t.id === active.id)
    const overIndex = allTiles.findIndex((t) => t.id === over.id)
    if (activeIndex === -1 || overIndex === -1) return

    const overTile = allTiles[overIndex]
    const beforePos = overIndex > 0 ? allTiles[overIndex - 1].position : undefined
    const afterPos = overTile.position
    const newPos = computePosition(
      activeIndex > overIndex ? beforePos : afterPos,
      activeIndex > overIndex ? afterPos : (overIndex + 1 < allTiles.length ? allTiles[overIndex + 1].position : undefined)
    )

    tilesApi.move(id!, active.id as string, {
      sectionId: overTile.sectionId,
      position: newPos,
    }).then(() => qc.invalidateQueries({ queryKey: ['tiles', id] }))
  }

  if (wsLoading) return <Layout><p className="text-gray-500">Loading...</p></Layout>
  if (!workspace) return <Layout><p className="text-red-600">Workspace not found.</p></Layout>

  const ungroupedTiles = tiles.filter((t) => t.sectionId === null)

  return (
    <Layout>
      <div className="max-w-3xl">
        <div className="flex items-center gap-4 mb-6">
          <Link to="/dashboard" className="text-sm text-gray-500 hover:text-gray-700 transition-colors">
            ← Dashboard
          </Link>
          <h1 className="text-2xl font-bold text-gray-900 flex-1">{workspace.name}</h1>
          <button
            onClick={() => deleteWorkspaceMutation.mutate()}
            disabled={deleteWorkspaceMutation.isPending}
            className="text-sm text-red-500 hover:text-red-700 border border-red-200 hover:border-red-400 px-3 py-1.5 rounded-lg disabled:opacity-50 transition-colors"
          >
            Delete workspace
          </button>
        </div>

        {workspace.description && (
          <p className="text-gray-500 text-sm mb-6">{workspace.description}</p>
        )}

        <div className="flex items-center gap-3 mb-6 flex-wrap">
          {addingSection ? (
            <div className="flex gap-2 items-center">
              <input
                autoFocus
                value={sectionName}
                onChange={(e) => setSectionName(e.target.value)}
                onKeyDown={(e) => { if (e.key === 'Enter') { e.preventDefault(); if (sectionName.trim()) createSectionMutation.mutate() } if (e.key === 'Escape') setAddingSection(false) }}
                placeholder="Section name — press Enter to add"
                className="border border-gray-300 rounded px-2 py-1 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500 w-56"
              />
              <button type="button" onClick={() => setAddingSection(false)} className="text-xs text-gray-400 hover:text-gray-600">Cancel</button>
            </div>
          ) : (
            <button
              onClick={() => setAddingSection(true)}
              className="text-sm text-gray-500 hover:text-indigo-600 border border-dashed border-gray-300 hover:border-indigo-400 px-3 py-1.5 rounded-lg transition-colors"
            >
              + Add section
            </button>
          )}
          {!addingUngrouped && (
            <button
              onClick={() => setAddingUngrouped(true)}
              className="text-sm text-gray-500 hover:text-indigo-600 border border-dashed border-gray-300 hover:border-indigo-400 px-3 py-1.5 rounded-lg transition-colors"
            >
              + Add tile
            </button>
          )}
        </div>

        <DndContext sensors={sensors} collisionDetection={closestCenter} onDragEnd={handleDragEnd}>
          {/* Ungrouped tiles */}
          {(ungroupedTiles.length > 0 || addingUngrouped) && (
            <div className="mb-6">
              <p className="text-xs text-gray-400 uppercase tracking-wide mb-2 font-medium">Ungrouped</p>
              <div className="space-y-2">
                <SortableContext items={ungroupedTiles.map((t) => t.id)} strategy={verticalListSortingStrategy}>
                  {ungroupedTiles.map((tile) => (
                    <TileCard
                      key={tile.id}
                      tile={tile}
                      wsId={id!}
                      onDelete={() => deleteTileMutation.mutate(tile.id)}
                    />
                  ))}
                </SortableContext>
              </div>
              {addingUngrouped ? (
                <AddTileForm wsId={id!} sectionId={null} onDone={() => setAddingUngrouped(false)} />
              ) : (
                <button
                  onClick={() => setAddingUngrouped(true)}
                  className="mt-2 text-sm text-gray-400 hover:text-indigo-600 transition-colors"
                >
                  + Add tile
                </button>
              )}
            </div>
          )}

          {/* Sections */}
          {sections.map((section) => (
            <SectionBlock
              key={section.id}
              section={section}
              tiles={tiles.filter((t) => t.sectionId === section.id)}
              wsId={id!}
              onDeleteSection={() => deleteSectionMutation.mutate(section.id)}
              onDeleteTile={(tileId) => deleteTileMutation.mutate(tileId)}
            />
          ))}
        </DndContext>

        {sections.length === 0 && ungroupedTiles.length === 0 && !addingUngrouped && (
          <div className="text-center py-12 text-gray-400">
            <p className="mb-3">No tiles yet.</p>
            <button
              onClick={() => setAddingUngrouped(true)}
              className="text-sm text-indigo-600 hover:text-indigo-700 font-medium"
            >
              Add your first tile
            </button>
          </div>
        )}

        {sections.length === 0 && ungroupedTiles.length === 0 && !addingUngrouped && (
          <div className="text-center mt-2">
            <button
              onClick={() => setAddingSection(true)}
              className="text-sm text-gray-400 hover:text-gray-600"
            >
              or add a section to organize tiles
            </button>
          </div>
        )}
      </div>
    </Layout>
  )
}

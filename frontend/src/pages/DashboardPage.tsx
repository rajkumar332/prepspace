import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { workspacesApi, WorkspaceInput } from '../api/workspaces'
import { progressApi } from '../api/progress'
import { Layout } from '../components/Layout'

export function DashboardPage() {
  const qc = useQueryClient()
  const navigate = useNavigate()
  const [newName, setNewName] = useState('')
  const [newDesc, setNewDesc] = useState('')
  const [createError, setCreateError] = useState('')

  const { data: workspaces = [], isLoading, error } = useQuery({
    queryKey: ['workspaces'],
    queryFn: workspacesApi.list,
  })

  const createMutation = useMutation({
    mutationFn: (data: WorkspaceInput) => workspacesApi.create(data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['workspaces'] })
      setNewName('')
      setNewDesc('')
      setCreateError('')
    },
    onError: (err) => {
      setCreateError(err instanceof Error ? err.message : 'Failed to create workspace')
    },
  })

  const handleCreate = () => {
    if (!newName.trim()) return
    setCreateError('')
    createMutation.mutate({ name: newName.trim(), description: newDesc.trim() })
  }

  const deleteMutation = useMutation({
    mutationFn: (id: string) => workspacesApi.delete(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['workspaces'] }),
  })

  const { data: recentTiles = [] } = useQuery({
    queryKey: ['progress-recent'],
    queryFn: progressApi.getRecent,
  })

  return (
    <Layout>
      <h1 className="text-2xl font-bold text-gray-900 mb-4">Workspaces</h1>

      {/* Persistent quickadd — always visible */}
      <div className="flex gap-2 mb-6">
        <div className="relative flex-1">
          <input
            value={newName}
            onChange={(e) => { setNewName(e.target.value); setCreateError('') }}
            onKeyDown={(e) => { if (e.key === 'Enter') handleCreate() }}
            placeholder="New workspace name — press Enter to create"
            className="w-full border border-gray-200 rounded-xl px-4 py-3 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-400 bg-white placeholder-gray-400"
          />
          {createMutation.isPending && (
            <span className="absolute right-4 top-1/2 -translate-y-1/2 text-xs text-gray-400">Creating…</span>
          )}
        </div>
        <input
          value={newDesc}
          onChange={(e) => setNewDesc(e.target.value)}
          onKeyDown={(e) => { if (e.key === 'Enter') handleCreate() }}
          placeholder="Description (optional)"
          className="border border-gray-200 rounded-xl px-4 py-3 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-400 bg-white placeholder-gray-400 w-52"
        />
      </div>
      {createError && <p className="text-red-600 text-sm mb-4">{createError}</p>}

      {isLoading && <p className="text-gray-500 text-sm">Loading...</p>}
      {error && <p className="text-red-600 text-sm">Failed to load workspaces.</p>}

      {!isLoading && workspaces.length === 0 && (
        <div className="text-center py-16 text-gray-400">
          <p className="text-lg">No workspaces yet.</p>
          <p className="text-sm mt-1">Create one to get started.</p>
        </div>
      )}

      {recentTiles.length > 0 && (
        <div className="mb-8">
          <h2 className="text-sm font-semibold text-gray-500 uppercase mb-3">Recent Activity</h2>
          <div className="bg-white border border-gray-200 rounded-xl divide-y divide-gray-100">
            {recentTiles.map((tile) => (
              <Link key={tile.id} to={`/workspaces/${tile.workspaceId}/tiles/${tile.id}`} className="flex items-center gap-3 px-4 py-3 hover:bg-gray-50 transition-colors">
                <div className="flex-1 min-w-0">
                  <p className="text-sm font-medium text-gray-800 truncate">{tile.title}</p>
                  <p className="text-xs text-gray-400">{tile.workspaceName}</p>
                </div>
                <div className="text-right">
                  <span className="text-xs bg-gray-100 text-gray-500 px-1.5 py-0.5 rounded">{tile.status.replace(/_/g, ' ')}</span>
                  <p className="text-xs text-gray-400 mt-0.5">{new Date(tile.updatedAt).toLocaleDateString()}</p>
                </div>
              </Link>
            ))}
          </div>
        </div>
      )}

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {workspaces.map((ws) => (
          <div
            key={ws.id}
            onClick={() => navigate(`/workspaces/${ws.id}`)}
            className="bg-white border border-gray-200 rounded-xl p-5 flex flex-col gap-3 cursor-pointer hover:border-indigo-300 hover:shadow-sm transition-all"
          >
            <div className="flex-1">
              <p className="font-semibold text-gray-900">{ws.name}</p>
              {ws.description && (
                <p className="text-sm text-gray-500 mt-1 line-clamp-2">{ws.description}</p>
              )}
            </div>
            <div className="flex items-center justify-between">
              <span className="text-xs text-gray-400">
                {new Date(ws.createdAt).toLocaleDateString()}
              </span>
              <button
                onClick={(e) => { e.stopPropagation(); deleteMutation.mutate(ws.id) }}
                disabled={deleteMutation.isPending}
                className="text-xs text-red-500 hover:text-red-700 disabled:opacity-50"
              >
                Delete
              </button>
            </div>
          </div>
        ))}
      </div>
    </Layout>
  )
}

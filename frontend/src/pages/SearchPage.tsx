import { useState, useCallback, useRef } from 'react'
import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { searchApi, SearchResult } from '../api/search'
import { Layout } from '../components/Layout'

function groupResults(results: SearchResult[]) {
  return {
    workspace: results.filter((r) => r.type === 'workspace'),
    tile: results.filter((r) => r.type === 'tile'),
    note: results.filter((r) => r.type === 'note'),
  }
}

function resultLink(r: SearchResult): string {
  if (r.type === 'workspace') return `/workspaces/${r.workspaceId}`
  if (r.type === 'tile') return `/workspaces/${r.workspaceId}/tiles/${r.id}`
  return `/workspaces/${r.workspaceId}/tiles/${r.tileId}`
}

const typeLabel: Record<string, string> = { workspace: 'Workspace', tile: 'Tile', note: 'Note' }

export function SearchPage() {
  const [inputValue, setInputValue] = useState('')
  const [query, setQuery] = useState('')
  const debounceTimer = useRef<ReturnType<typeof setTimeout> | null>(null)

  const handleChange = useCallback((value: string) => {
    setInputValue(value)
    if (debounceTimer.current) clearTimeout(debounceTimer.current)
    debounceTimer.current = setTimeout(() => setQuery(value), 300)
  }, [])

  const { data: results = [], isFetching } = useQuery({
    queryKey: ['search', query],
    queryFn: () => searchApi.search(query),
    enabled: query.length >= 2,
  })

  const grouped = groupResults(results)
  const hasResults = results.length > 0
  const sections = [
    { key: 'workspace', label: 'Workspaces', items: grouped.workspace },
    { key: 'tile', label: 'Tiles', items: grouped.tile },
    { key: 'note', label: 'Notes', items: grouped.note },
  ] as const

  return (
    <Layout>
      <div className="max-w-2xl mx-auto">
        <h1 className="text-2xl font-bold text-gray-900 mb-6">Search</h1>
        <div className="relative mb-6">
          <input
            value={inputValue}
            onChange={(e) => handleChange(e.target.value)}
            placeholder="Search workspaces, tiles, notes..."
            autoFocus
            className="w-full border border-gray-300 rounded-xl px-4 py-3 pr-10 text-sm focus:outline-none focus:ring-2 focus:ring-indigo-500"
          />
          {isFetching && (
            <span className="absolute right-3 top-3 text-gray-400 text-xs">Searching...</span>
          )}
        </div>

        {query.length < 2 && (
          <div className="text-center py-16 text-gray-400">
            <p className="text-sm">Type at least 2 characters to search.</p>
          </div>
        )}

        {query.length >= 2 && !isFetching && !hasResults && (
          <div className="text-center py-16 text-gray-400">
            <p className="text-sm">No results for "{query}".</p>
          </div>
        )}

        {hasResults && sections.map(({ key, label, items }) =>
          items.length > 0 ? (
            <div key={key} className="mb-6">
              <h2 className="text-xs font-semibold text-gray-500 uppercase mb-2">{label}</h2>
              <div className="bg-white border border-gray-200 rounded-xl divide-y divide-gray-100">
                {items.map((r) => (
                  <Link key={r.id} to={resultLink(r)} className="flex items-start gap-3 px-4 py-3 hover:bg-gray-50 transition-colors">
                    <span className="text-xs bg-gray-100 text-gray-500 px-1.5 py-0.5 rounded mt-0.5 whitespace-nowrap">
                      {typeLabel[r.type]}
                    </span>
                    <div className="flex-1 min-w-0">
                      <p className="text-sm font-medium text-gray-800 truncate">{r.title || '(untitled)'}</p>
                      {r.excerpt && (
                        <p className="text-xs text-gray-500 mt-0.5 line-clamp-2">{r.excerpt}</p>
                      )}
                    </div>
                  </Link>
                ))}
              </div>
            </div>
          ) : null
        )}
      </div>
    </Layout>
  )
}

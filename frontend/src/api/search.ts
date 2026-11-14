import { api } from './client'

export type SearchResultType = 'workspace' | 'tile' | 'note'

export interface SearchResult {
  type: SearchResultType
  id: string
  workspaceId: string
  tileId: string | null
  title: string
  excerpt: string
}

export const searchApi = {
  search: (q: string) => api.get<SearchResult[]>(`/search?q=${encodeURIComponent(q)}`),
}

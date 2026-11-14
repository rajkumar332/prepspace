import { api } from './client'

export type TileClassification = 'general' | 'coding' | 'resource' | 'revision' | 'project'
export type TileStatus = 'not_started' | 'in_progress' | 'completed' | 'needs_revision'

export interface Tile {
  id: string
  workspaceId: string
  sectionId: string | null
  title: string
  description: string
  classification: TileClassification
  status: TileStatus
  position: number
  createdAt: string
  updatedAt: string
}

export const tilesApi = {
  list: (wsId: string) => api.get<Tile[]>(`/workspaces/${wsId}/tiles`),
  create: (wsId: string, data: { title: string; description?: string; classification?: TileClassification; sectionId?: string | null }) =>
    api.post<Tile>(`/workspaces/${wsId}/tiles`, data),
  update: (wsId: string, id: string, data: Partial<Pick<Tile, 'title' | 'description' | 'classification' | 'status'>>) =>
    api.put<Tile>(`/workspaces/${wsId}/tiles/${id}`, data),
  get: (wsId: string, id: string) => api.get<Tile>(`/workspaces/${wsId}/tiles/${id}`),
  move: (wsId: string, id: string, data: { sectionId?: string | null; position: number }) =>
    api.post<void>(`/workspaces/${wsId}/tiles/${id}/move`, data),
  reorder: (wsId: string, items: { id: string; sectionId?: string | null; position: number }[]) =>
    api.post<void>(`/workspaces/${wsId}/tiles/reorder`, items),
  delete: (wsId: string, id: string) =>
    api.delete<void>(`/workspaces/${wsId}/tiles/${id}`),
}

import { api } from './client'

export interface Reference {
  id: string
  tileId: string
  url: string
  title: string
  description: string
  source: string
  important: boolean
  reviewed: boolean
  createdAt: string
  updatedAt: string
}

export const referencesApi = {
  list: (wsId: string, tileId: string) =>
    api.get<Reference[]>(`/workspaces/${wsId}/tiles/${tileId}/references`),
  create: (wsId: string, tileId: string, data: { url: string; title?: string; description?: string; source?: string }) =>
    api.post<Reference>(`/workspaces/${wsId}/tiles/${tileId}/references`, data),
  update: (wsId: string, tileId: string, id: string, data: Partial<Pick<Reference, 'url' | 'title' | 'description' | 'source' | 'important' | 'reviewed'>>) =>
    api.put<Reference>(`/workspaces/${wsId}/tiles/${tileId}/references/${id}`, data),
  delete: (wsId: string, tileId: string, id: string) =>
    api.delete<void>(`/workspaces/${wsId}/tiles/${tileId}/references/${id}`),
}

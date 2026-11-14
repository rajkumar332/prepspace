import { api } from './client'

export interface Note {
  id: string
  tileId: string
  title: string
  content: string
  pinned: boolean
  createdAt: string
  updatedAt: string
}

export const notesApi = {
  list: (wsId: string, tileId: string) =>
    api.get<Note[]>(`/workspaces/${wsId}/tiles/${tileId}/notes`),
  create: (wsId: string, tileId: string, data: { title: string; content: string }) =>
    api.post<Note>(`/workspaces/${wsId}/tiles/${tileId}/notes`, data),
  update: (wsId: string, tileId: string, id: string, data: { title: string; content: string }) =>
    api.put<Note>(`/workspaces/${wsId}/tiles/${tileId}/notes/${id}`, data),
  togglePin: (wsId: string, tileId: string, id: string) =>
    api.post<Note>(`/workspaces/${wsId}/tiles/${tileId}/notes/${id}/pin`, {}),
  delete: (wsId: string, tileId: string, id: string) =>
    api.delete<void>(`/workspaces/${wsId}/tiles/${tileId}/notes/${id}`),
}

import { api } from './client'

export interface Workspace {
  id: string
  userId: string
  name: string
  description: string
  createdAt: string
  updatedAt: string
}

export interface WorkspaceInput {
  name: string
  description: string
}

export const workspacesApi = {
  list: () => api.get<Workspace[]>('/workspaces'),
  get: (id: string) => api.get<Workspace>(`/workspaces/${id}`),
  create: (data: WorkspaceInput) => api.post<Workspace>('/workspaces', data),
  update: (id: string, data: WorkspaceInput) => api.put<Workspace>(`/workspaces/${id}`, data),
  delete: (id: string) => api.delete<void>(`/workspaces/${id}`),
}

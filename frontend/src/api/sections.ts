import { api } from './client'

export interface Section {
  id: string
  workspaceId: string
  name: string
  position: number
  collapsed: boolean
  createdAt: string
  updatedAt: string
}

export const sectionsApi = {
  list: (wsId: string) => api.get<Section[]>(`/workspaces/${wsId}/sections`),
  create: (wsId: string, name: string) =>
    api.post<Section>(`/workspaces/${wsId}/sections`, { name }),
  update: (wsId: string, id: string, data: Partial<Pick<Section, 'name' | 'collapsed'>>) =>
    api.put<Section>(`/workspaces/${wsId}/sections/${id}`, data),
  reorder: (wsId: string, items: { id: string; position: number }[]) =>
    api.post<void>(`/workspaces/${wsId}/sections/reorder`, items),
  delete: (wsId: string, id: string) =>
    api.delete<void>(`/workspaces/${wsId}/sections/${id}`),
}

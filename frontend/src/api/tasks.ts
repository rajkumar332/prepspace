import { api } from './client'

export type TaskPriority = 'low' | 'medium' | 'high'

export interface Task {
  id: string
  tileId: string
  title: string
  description: string
  done: boolean
  priority: TaskPriority
  dueDate: string | null
  createdAt: string
  updatedAt: string
}

export const tasksApi = {
  list: (wsId: string, tileId: string) =>
    api.get<Task[]>(`/workspaces/${wsId}/tiles/${tileId}/tasks`),
  create: (wsId: string, tileId: string, data: { title: string; description?: string; priority?: TaskPriority; dueDate?: string }) =>
    api.post<Task>(`/workspaces/${wsId}/tiles/${tileId}/tasks`, data),
  update: (wsId: string, tileId: string, id: string, data: { title: string; description?: string; priority?: TaskPriority; dueDate?: string }) =>
    api.put<Task>(`/workspaces/${wsId}/tiles/${tileId}/tasks/${id}`, data),
  toggle: (wsId: string, tileId: string, id: string) =>
    api.post<Task>(`/workspaces/${wsId}/tiles/${tileId}/tasks/${id}/toggle`, {}),
  delete: (wsId: string, tileId: string, id: string) =>
    api.delete<void>(`/workspaces/${wsId}/tiles/${tileId}/tasks/${id}`),
}

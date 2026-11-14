import { api } from './client'

export interface WorkspaceProgress {
  workspaceId: string
  workspaceName: string
  totalTiles: number
  completedTiles: number
  totalTasks: number
  completedTasks: number
  totalCoding: number
  solvedCoding: number
}

export interface RecentTile {
  id: string
  workspaceId: string
  workspaceName: string
  title: string
  status: string
  updatedAt: string
}

export const progressApi = {
  getProgress: () => api.get<WorkspaceProgress[]>('/progress'),
  getRecent: () => api.get<RecentTile[]>('/progress/recent'),
}

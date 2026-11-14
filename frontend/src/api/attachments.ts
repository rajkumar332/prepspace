import { api } from './client'

const API_BASE = (import.meta.env.VITE_API_BASE_URL as string | undefined) ?? ''

export interface Attachment {
  id: string
  tileId: string
  originalName: string
  mimeType: string
  sizeBytes: number
  createdAt: string
}

export const attachmentsApi = {
  list: (wsId: string, tileId: string) =>
    api.get<Attachment[]>(`/workspaces/${wsId}/tiles/${tileId}/attachments`),
  upload: async (wsId: string, tileId: string, file: File): Promise<Attachment> => {
    const formData = new FormData()
    formData.append('file', file)
    const response = await fetch(`${API_BASE}/api/workspaces/${wsId}/tiles/${tileId}/attachments`, {
      method: 'POST',
      body: formData,
      credentials: 'include',
    })
    if (!response.ok) {
      const data = await response.json().catch(() => ({})) as { error?: string }
      throw new Error(data.error ?? 'Upload failed')
    }
    return response.json() as Promise<Attachment>
  },
  downloadUrl: (wsId: string, tileId: string, id: string) =>
    `${API_BASE}/api/workspaces/${wsId}/tiles/${tileId}/attachments/${id}/download`,
  delete: (wsId: string, tileId: string, id: string) =>
    api.delete<void>(`/workspaces/${wsId}/tiles/${tileId}/attachments/${id}`),
}

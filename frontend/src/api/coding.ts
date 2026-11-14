import { api } from './client'

export type CodingDifficulty = 'easy' | 'medium' | 'hard'
export type CodingStatus = 'not_started' | 'in_progress' | 'solved' | 'needs_revision'

export interface CodingQuestion {
  id: string
  tileId: string
  title: string
  problem: string
  solution: string
  difficulty: CodingDifficulty
  status: CodingStatus
  language: string
  source: string
  tags: string[]
  timeComplexity: string
  spaceComplexity: string
  createdAt: string
  updatedAt: string
}

export interface TestCase {
  id: string
  questionId: string
  input: string
  expectedOutput: string
  createdAt: string
}

export const codingApi = {
  list: (wsId: string, tileId: string) =>
    api.get<CodingQuestion[]>(`/workspaces/${wsId}/tiles/${tileId}/coding`),
  create: (wsId: string, tileId: string, data: Partial<CodingQuestion>) =>
    api.post<CodingQuestion>(`/workspaces/${wsId}/tiles/${tileId}/coding`, data),
  update: (wsId: string, tileId: string, id: string, data: Partial<CodingQuestion>) =>
    api.put<CodingQuestion>(`/workspaces/${wsId}/tiles/${tileId}/coding/${id}`, data),
  delete: (wsId: string, tileId: string, id: string) =>
    api.delete<void>(`/workspaces/${wsId}/tiles/${tileId}/coding/${id}`),
  listTestCases: (wsId: string, tileId: string, questionId: string) =>
    api.get<TestCase[]>(`/workspaces/${wsId}/tiles/${tileId}/coding/${questionId}/testcases`),
  createTestCase: (wsId: string, tileId: string, questionId: string, data: { input: string; expectedOutput: string }) =>
    api.post<TestCase>(`/workspaces/${wsId}/tiles/${tileId}/coding/${questionId}/testcases`, data),
  deleteTestCase: (wsId: string, tileId: string, questionId: string, tcId: string) =>
    api.delete<void>(`/workspaces/${wsId}/tiles/${tileId}/coding/${questionId}/testcases/${tcId}`),
}

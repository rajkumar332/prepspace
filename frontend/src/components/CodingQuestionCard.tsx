import { useState, useEffect } from 'react'
import { CodingQuestion, CodingDifficulty, CodingStatus } from '../api/coding'

const difficultyColors: Record<CodingDifficulty, string> = {
  easy: 'bg-green-100 text-green-700',
  medium: 'bg-yellow-100 text-yellow-700',
  hard: 'bg-red-100 text-red-700',
}

const statusColors: Record<CodingStatus, string> = {
  not_started: 'bg-gray-100 text-gray-600',
  in_progress: 'bg-blue-100 text-blue-700',
  solved: 'bg-green-100 text-green-700',
  needs_revision: 'bg-orange-100 text-orange-700',
}

interface EditForm {
  problem: string
  solution: string
  language: string
  difficulty: CodingDifficulty
  source: string
  timeComplexity: string
  spaceComplexity: string
}

interface Props {
  question: CodingQuestion
  onStatusChange: (status: CodingStatus) => void
  onUpdate: (data: Partial<CodingQuestion>) => void
  onDelete: () => void
}

export function CodingQuestionCard({ question, onStatusChange, onUpdate, onDelete }: Props) {
  const [expanded, setExpanded] = useState(false)
  const [form, setForm] = useState<EditForm>({
    problem: question.problem,
    solution: question.solution,
    language: question.language,
    difficulty: question.difficulty,
    source: question.source,
    timeComplexity: question.timeComplexity,
    spaceComplexity: question.spaceComplexity,
  })
  const [dirty, setDirty] = useState(false)

  // Sync form from server when question id changes (new card) or when not dirty (after save)
  useEffect(() => {
    if (!dirty) {
      setForm({
        problem: question.problem,
        solution: question.solution,
        language: question.language,
        difficulty: question.difficulty,
        source: question.source,
        timeComplexity: question.timeComplexity,
        spaceComplexity: question.spaceComplexity,
      })
    }
  }, [question.id]) // eslint-disable-line react-hooks/exhaustive-deps

  const field = (key: keyof EditForm, value: string) => {
    setForm((f) => ({ ...f, [key]: value as CodingDifficulty }))
    setDirty(true)
  }

  const save = () => {
    onUpdate(form)
    setDirty(false)
  }

  const discard = () => {
    setForm({
      problem: question.problem,
      solution: question.solution,
      language: question.language,
      difficulty: question.difficulty,
      source: question.source,
      timeComplexity: question.timeComplexity,
      spaceComplexity: question.spaceComplexity,
    })
    setDirty(false)
  }

  return (
    <div className="border border-gray-200 rounded-lg overflow-hidden bg-white">
      {/* Header */}
      <div
        className="flex items-center gap-3 p-4 cursor-pointer hover:bg-gray-50 transition-colors"
        onClick={() => setExpanded(!expanded)}
      >
        <span className="text-gray-400 text-sm">{expanded ? '▾' : '▸'}</span>
        <div className="flex-1 min-w-0">
          <span className="font-medium text-gray-800 text-sm">{question.title}</span>
          <div className="flex items-center gap-2 mt-1">
            <span className={`text-xs px-1.5 py-0.5 rounded font-medium ${difficultyColors[question.difficulty]}`}>
              {question.difficulty}
            </span>
            <span className={`text-xs px-1.5 py-0.5 rounded ${statusColors[question.status]}`}>
              {question.status.replace(/_/g, ' ')}
            </span>
            <span className="text-xs text-gray-400">{question.language}</span>
            {question.source && <span className="text-xs text-gray-400 truncate">{question.source}</span>}
          </div>
        </div>
        <select
          value={question.status}
          onChange={(e) => { e.stopPropagation(); onStatusChange(e.target.value as CodingStatus) }}
          onClick={(e) => e.stopPropagation()}
          className="text-xs border border-gray-200 rounded px-2 py-1 bg-white shrink-0"
        >
          <option value="not_started">Not Started</option>
          <option value="in_progress">In Progress</option>
          <option value="solved">Solved</option>
          <option value="needs_revision">Needs Revision</option>
        </select>
        <button
          onClick={(e) => { e.stopPropagation(); onDelete() }}
          className="text-xs text-gray-300 hover:text-red-500 transition-colors shrink-0"
        >
          ✕
        </button>
      </div>

      {/* Expanded editable panel */}
      {expanded && (
        <div className="border-t border-gray-200 p-4 space-y-4 bg-gray-50">
          {/* Difficulty, Language, Source */}
          <div className="flex flex-wrap gap-2">
            <select
              value={form.difficulty}
              onChange={(e) => {
                const v = e.target.value as CodingDifficulty
                setForm((f) => ({ ...f, difficulty: v }))
                onUpdate({ difficulty: v })
              }}
              className="text-xs border border-gray-200 rounded px-2 py-1.5 bg-white focus:outline-none focus:ring-1 focus:ring-indigo-400"
            >
              <option value="easy">Easy</option>
              <option value="medium">Medium</option>
              <option value="hard">Hard</option>
            </select>
            <input
              value={form.language}
              onChange={(e) => field('language', e.target.value)}
              onBlur={() => { if (dirty) save() }}
              placeholder="Language (e.g. go, python)"
              className="text-xs border border-gray-200 rounded px-2 py-1.5 bg-white flex-1 min-w-28 focus:outline-none focus:ring-1 focus:ring-indigo-400"
            />
            <input
              value={form.source}
              onChange={(e) => field('source', e.target.value)}
              onBlur={() => { if (dirty) save() }}
              placeholder="Source (e.g. LeetCode #1)"
              className="text-xs border border-gray-200 rounded px-2 py-1.5 bg-white flex-1 min-w-28 focus:outline-none focus:ring-1 focus:ring-indigo-400"
            />
          </div>

          {/* Problem */}
          <div>
            <h4 className="text-xs font-semibold text-gray-500 uppercase mb-1.5">Problem</h4>
            <textarea
              value={form.problem}
              onChange={(e) => field('problem', e.target.value)}
              rows={4}
              placeholder="Describe the problem statement…"
              className="w-full text-sm text-gray-700 font-mono bg-white p-3 rounded border border-gray-200 focus:outline-none focus:ring-1 focus:ring-indigo-400 resize-y"
            />
          </div>

          {/* Solution */}
          <div>
            <h4 className="text-xs font-semibold text-gray-500 uppercase mb-1.5">Solution</h4>
            <textarea
              value={form.solution}
              onChange={(e) => field('solution', e.target.value)}
              rows={6}
              placeholder="Write your solution code or approach…"
              className="w-full text-sm text-gray-700 font-mono bg-white p-3 rounded border border-gray-200 focus:outline-none focus:ring-1 focus:ring-indigo-400 resize-y"
            />
          </div>

          {/* Complexities */}
          <div className="flex gap-3">
            <input
              value={form.timeComplexity}
              onChange={(e) => field('timeComplexity', e.target.value)}
              onBlur={() => { if (dirty) save() }}
              placeholder="Time complexity (e.g. O(n log n))"
              className="text-xs border border-gray-200 rounded px-2 py-1.5 bg-white flex-1 focus:outline-none focus:ring-1 focus:ring-indigo-400"
            />
            <input
              value={form.spaceComplexity}
              onChange={(e) => field('spaceComplexity', e.target.value)}
              onBlur={() => { if (dirty) save() }}
              placeholder="Space complexity (e.g. O(1))"
              className="text-xs border border-gray-200 rounded px-2 py-1.5 bg-white flex-1 focus:outline-none focus:ring-1 focus:ring-indigo-400"
            />
          </div>

          {/* Save / Discard */}
          {dirty && (
            <div className="flex gap-2 pt-1">
              <button
                onClick={save}
                className="text-xs bg-indigo-600 hover:bg-indigo-700 text-white px-3 py-1.5 rounded-lg"
              >
                Save changes
              </button>
              <button
                onClick={discard}
                className="text-xs text-gray-500 border border-gray-200 px-3 py-1.5 rounded-lg hover:bg-gray-100"
              >
                Discard
              </button>
            </div>
          )}

          {question.tags.length > 0 && (
            <div className="flex flex-wrap gap-1 pt-1">
              {question.tags.map((tag) => (
                <span key={tag} className="text-xs bg-gray-200 text-gray-600 px-2 py-0.5 rounded">
                  {tag}
                </span>
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  )
}

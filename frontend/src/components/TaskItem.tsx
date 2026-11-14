import { Task, TaskPriority } from '../api/tasks'

const priorityColors: Record<TaskPriority, string> = {
  low: 'bg-gray-100 text-gray-600',
  medium: 'bg-yellow-100 text-yellow-700',
  high: 'bg-red-100 text-red-700',
}

interface Props {
  task: Task
  onToggle: () => void
  onDelete: () => void
}

export function TaskItem({ task, onToggle, onDelete }: Props) {
  return (
    <div className={`flex items-start gap-3 py-2 ${task.done ? 'opacity-60' : ''}`}>
      <input
        type="checkbox"
        checked={task.done}
        onChange={onToggle}
        className="mt-0.5 w-4 h-4 rounded border-gray-300 text-indigo-600 cursor-pointer"
      />
      <div className="flex-1 min-w-0">
        <span className={`text-sm ${task.done ? 'line-through text-gray-400' : 'text-gray-800'}`}>
          {task.title}
        </span>
        {task.description && (
          <p className="text-xs text-gray-400 mt-0.5 truncate">{task.description}</p>
        )}
        <div className="flex items-center gap-2 mt-1">
          <span className={`text-xs px-1.5 py-0.5 rounded font-medium ${priorityColors[task.priority]}`}>
            {task.priority}
          </span>
          {task.dueDate && (
            <span className="text-xs text-gray-400">{task.dueDate}</span>
          )}
        </div>
      </div>
      <button
        onClick={onDelete}
        className="text-xs text-gray-300 hover:text-red-500 transition-colors mt-0.5"
        title="Delete task"
      >
        ✕
      </button>
    </div>
  )
}

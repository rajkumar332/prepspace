import { Link } from 'react-router-dom'

const features = [
  {
    icon: '🗂️',
    title: 'Workspaces',
    description: 'Group your preparation goals into separate workspaces — interview prep, a course, a side project.',
  },
  {
    icon: '🧩',
    title: 'Sections & Tiles',
    description: 'Break each workspace into sections and tiles. Drag to reorder. Classify tiles by type and track their status.',
  },
  {
    icon: '📝',
    title: 'Rich Notes',
    description: 'Write long-form notes with a rich text editor. Pin the important ones so they stay at the top.',
  },
  {
    icon: '🔗',
    title: 'References',
    description: 'Save URLs with important and reviewed flags. Never lose a useful article or doc again.',
  },
  {
    icon: '💻',
    title: 'Coding Questions',
    description: 'Track coding problems with difficulty, language, your solution, and time/space complexity.',
  },
  {
    icon: '📊',
    title: 'Progress Tracking',
    description: 'See recent activity across all workspaces and completion status for every tile at a glance.',
  },
]

export function LandingPage() {
  return (
    <div className="min-h-screen bg-gray-50 flex flex-col">
      {/* Nav */}
      <nav className="bg-white border-b border-gray-200 px-6 py-4 flex items-center justify-between">
        <span className="text-xl font-bold text-indigo-600">PrepSpace</span>
        <div className="flex items-center gap-3">
          <Link
            to="/login"
            className="text-sm text-gray-600 hover:text-gray-900 font-medium px-3 py-1.5"
          >
            Sign in
          </Link>
          <Link
            to="/register"
            className="text-sm bg-indigo-600 hover:bg-indigo-700 text-white font-medium px-4 py-1.5 rounded-lg transition-colors"
          >
            Get started
          </Link>
        </div>
      </nav>

      {/* Hero */}
      <section className="flex-1 flex flex-col items-center justify-center text-center px-6 py-24">
        <h1 className="text-4xl sm:text-5xl font-bold text-gray-900 leading-tight max-w-2xl">
          Your personal <span className="text-indigo-600">preparation</span> hub
        </h1>
        <p className="mt-5 text-lg text-gray-500 max-w-xl">
          Organize study topics, track coding questions, write rich notes, and monitor your progress — all in one focused place.
        </p>
        <div className="mt-8 flex flex-wrap gap-3 justify-center">
          <Link
            to="/register"
            className="bg-indigo-600 hover:bg-indigo-700 text-white font-medium px-6 py-3 rounded-xl text-sm transition-colors"
          >
            Get started free
          </Link>
          <Link
            to="/login"
            className="bg-white hover:bg-gray-50 text-gray-700 font-medium px-6 py-3 rounded-xl text-sm border border-gray-200 transition-colors"
          >
            Sign in
          </Link>
        </div>
      </section>

      {/* Differentiation */}
      <section className="max-w-4xl mx-auto w-full px-6 pb-16">
        <h2 className="text-center text-sm font-semibold text-gray-400 uppercase tracking-wider mb-10">
          Why PrepSpace, not something else?
        </h2>
        <div className="grid gap-6 sm:grid-cols-3">
          <div className="bg-white border border-gray-200 rounded-xl p-6">
            <p className="text-xs font-semibold text-gray-400 uppercase mb-3">vs Notion / Obsidian</p>
            <p className="text-sm text-gray-600 leading-relaxed">
              General-purpose tools require building your own system from scratch. PrepSpace ships with the structure already in place — workspaces, tiles, notes, tasks, and coding questions are first-class concepts, not custom databases you have to wire up yourself.
            </p>
          </div>
          <div className="bg-white border border-gray-200 rounded-xl p-6">
            <p className="text-xs font-semibold text-gray-400 uppercase mb-3">vs LeetCode / NeetCode</p>
            <p className="text-sm text-gray-600 leading-relaxed">
              Coding platforms track problems, but nothing else. PrepSpace lets you pair each topic with notes, references, and tasks — so your system design prep, behavioral notes, and coding questions all live together in context, not scattered across tabs.
            </p>
          </div>
          <div className="bg-white border border-gray-200 rounded-xl p-6">
            <p className="text-xs font-semibold text-gray-400 uppercase mb-3">vs Anki / flashcard apps</p>
            <p className="text-sm text-gray-600 leading-relaxed">
              Spaced repetition is great for memorization, but preparation is more than recall. PrepSpace is for building understanding — writing out solutions, referencing docs, tracking what's done versus what still needs revision.
            </p>
          </div>
        </div>
      </section>

      {/* Features */}
      <section className="max-w-5xl mx-auto w-full px-6 pb-20">
        <h2 className="text-center text-sm font-semibold text-gray-400 uppercase tracking-wider mb-8">
          Everything you need to stay focused
        </h2>
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {features.map((f) => (
            <div
              key={f.title}
              className="bg-white border border-gray-200 rounded-xl p-5 flex gap-4"
            >
              <span className="text-2xl shrink-0">{f.icon}</span>
              <div>
                <h3 className="font-semibold text-gray-800 text-sm mb-1">{f.title}</h3>
                <p className="text-sm text-gray-500 leading-relaxed">{f.description}</p>
              </div>
            </div>
          ))}
        </div>
      </section>

      {/* Footer */}
      <footer className="border-t border-gray-200 py-6 text-center text-xs text-gray-400">
        PrepSpace · Built for focused preparation
      </footer>
    </div>
  )
}

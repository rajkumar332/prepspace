import { Link } from 'react-router-dom'

const diffs = [
  {
    label: 'vs Notion / Obsidian',
    stripe: 'linear-gradient(to right, #6366f1, #8b5cf6)',
    title: 'Structure ships with it',
    desc: 'General tools require you to build your own system. PrepSpace arrives with workspaces, tiles, notes, tasks, and coding questions as first-class concepts — zero setup.',
  },
  {
    label: 'vs LeetCode / NeetCode',
    stripe: 'linear-gradient(to right, #8b5cf6, #a855f7)',
    title: 'Context that actually sticks',
    desc: 'Coding platforms track problems and nothing else. PrepSpace pairs each topic with notes, references, and tasks — your whole prep lives together, not scattered across tabs.',
  },
  {
    label: 'vs Anki / flashcard apps',
    stripe: 'linear-gradient(to right, #06b6d4, #6366f1)',
    title: 'Built for understanding',
    desc: 'Spaced repetition helps with recall, but prep is more than memory. PrepSpace is for building real understanding — writing solutions, citing docs, tracking what needs revision.',
  },
]

type Feature = {
  icon: string
  iconColor: string
  glow: string
  title: string
  description: string
  span: 1 | 2 | 3
  chips?: string[]
}

const features: Feature[] = [
  {
    icon: '🗂️',
    iconColor: 'text-blue-400',
    glow: 'rgba(59,130,246,0.07)',
    title: 'Workspaces',
    description: 'Group your preparation into focused environments. Each workspace is fully isolated — one per goal, one per context.',
    span: 2,
    chips: ['Interview Prep', 'System Design', 'Side Project', 'Course Study'],
  },
  {
    icon: '📝',
    iconColor: 'text-emerald-400',
    glow: 'rgba(16,185,129,0.07)',
    title: 'Rich Notes',
    description: 'Write long-form notes with a full rich text editor. Pin the ones that matter so they stay at the top.',
    span: 1,
  },
  {
    icon: '🧩',
    iconColor: 'text-violet-400',
    glow: 'rgba(139,92,246,0.07)',
    title: 'Sections & Tiles',
    description: 'Break each workspace into sections and tiles. Classify by type, track status, drag to reorder.',
    span: 1,
  },
  {
    icon: '🔗',
    iconColor: 'text-amber-400',
    glow: 'rgba(245,158,11,0.07)',
    title: 'References',
    description: 'Save URLs with important and reviewed flags. Never lose a useful article or doc again.',
    span: 1,
  },
  {
    icon: '💻',
    iconColor: 'text-rose-400',
    glow: 'rgba(244,63,94,0.07)',
    title: 'Coding Questions',
    description: 'Track problems with difficulty, language, your solution, and time/space complexity.',
    span: 1,
  },
  {
    icon: '📊',
    iconColor: 'text-cyan-400',
    glow: 'rgba(6,182,212,0.07)',
    title: 'Progress Tracking',
    description: 'See recent activity across all workspaces and completion status for every tile, at a glance.',
    span: 3,
  },
]

export function LandingPage() {
  return (
    <div className="min-h-screen bg-slate-950 text-white flex flex-col">
      {/* Sticky Nav */}
      <nav
        className="sticky top-0 z-50 flex items-center justify-between px-6 py-4 border-b border-white/[0.06]"
        style={{ backdropFilter: 'blur(20px)', background: 'rgba(2,6,23,0.8)' }}
      >
        <span className="text-lg font-bold tracking-tight">
          <span className="text-indigo-400">Prep</span>
          <span className="text-white">Space</span>
        </span>
        <div className="flex items-center gap-2">
          <Link
            to="/login"
            className="text-sm text-slate-400 hover:text-white font-medium px-3 py-1.5 rounded-lg transition-colors"
          >
            Sign in
          </Link>
          <Link
            to="/register"
            className="text-sm bg-indigo-600 hover:bg-indigo-500 text-white font-semibold px-4 py-1.5 rounded-lg transition-colors"
          >
            Get started
          </Link>
        </div>
      </nav>

      {/* Hero */}
      <section className="relative flex flex-col items-center justify-center text-center px-6 py-28 overflow-hidden">
        {/* Radial glow */}
        <div
          className="absolute inset-0 pointer-events-none"
          style={{
            background:
              'radial-gradient(ellipse 80% 60% at 50% 0%, rgba(99,102,241,0.18) 0%, transparent 70%)',
          }}
        />
        {/* Dot grid */}
        <div
          className="absolute inset-0 pointer-events-none"
          style={{
            backgroundImage:
              'radial-gradient(circle, rgba(148,163,184,0.18) 1px, transparent 1px)',
            backgroundSize: '28px 28px',
            maskImage: 'radial-gradient(ellipse 70% 60% at 50% 50%, black 30%, transparent 100%)',
            WebkitMaskImage:
              'radial-gradient(ellipse 70% 60% at 50% 50%, black 30%, transparent 100%)',
          }}
        />

        {/* Badge */}
        <div className="relative inline-flex items-center gap-2 bg-indigo-500/10 border border-indigo-500/25 text-indigo-300 text-xs font-medium px-4 py-1.5 rounded-full mb-8">
          <span
            className="w-1.5 h-1.5 rounded-full bg-indigo-400"
            style={{ animation: 'pulse 2s infinite' }}
          />
          Your focused preparation system
        </div>

        {/* Headline */}
        <h1 className="relative text-5xl sm:text-6xl lg:text-7xl font-extrabold leading-[1.07] tracking-tight max-w-3xl">
          One place for{' '}
          <span
            className="inline-block bg-clip-text text-transparent"
            style={{
              backgroundImage: 'linear-gradient(135deg, #818cf8 0%, #c084fc 100%)',
            }}
          >
            everything
          </span>{' '}
          you're preparing
        </h1>

        <p className="relative mt-6 text-lg text-slate-400 max-w-lg leading-relaxed">
          Organize study topics, track coding questions, write rich notes, and monitor your
          progress — all in one focused place.
        </p>

        <div className="relative mt-10 flex flex-wrap gap-3 justify-center">
          <Link
            to="/register"
            className="bg-indigo-600 hover:bg-indigo-500 text-white font-semibold px-7 py-3 rounded-xl text-sm transition-all"
            style={{ boxShadow: '0 0 32px rgba(99,102,241,0.45)' }}
          >
            Get started free →
          </Link>
          <Link
            to="/login"
            className="bg-white/[0.05] hover:bg-white/[0.09] border border-white/10 text-slate-200 font-medium px-7 py-3 rounded-xl text-sm transition-colors"
          >
            Sign in
          </Link>
        </div>
      </section>

      {/* Differentiation */}
      <section className="max-w-5xl mx-auto w-full px-6 py-14">
        <p className="text-center text-xs font-semibold text-slate-500 uppercase tracking-widest mb-10">
          Why PrepSpace, not something else?
        </p>
        <div className="grid gap-4 sm:grid-cols-3">
          {diffs.map((d) => (
            <div
              key={d.label}
              className="relative bg-slate-900 border border-white/[0.07] rounded-2xl overflow-hidden p-7 hover:border-white/[0.14] transition-colors"
            >
              {/* Gradient top stripe */}
              <div className="absolute top-0 inset-x-0 h-[2px]" style={{ background: d.stripe }} />
              {/* vs badge */}
              <span className="inline-block text-[10px] font-semibold text-slate-500 tracking-widest uppercase bg-white/[0.04] border border-white/[0.06] px-2.5 py-1 rounded-full mb-6">
                {d.label}
              </span>
              <h3 className="text-xl font-bold text-white leading-snug mb-3">{d.title}</h3>
              <p className="text-sm text-slate-400 leading-relaxed">{d.desc}</p>
            </div>
          ))}
        </div>
      </section>

      {/* Features — bento grid */}
      <section className="max-w-5xl mx-auto w-full px-6 pb-16">
        <p className="text-center text-xs font-semibold text-slate-500 uppercase tracking-widest mb-10">
          Everything you need, nothing you don't
        </p>
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
          {features.map((f) => {
            const spanClass =
              f.span === 3
                ? 'sm:col-span-2 lg:col-span-3'
                : f.span === 2
                ? 'sm:col-span-2 lg:col-span-2'
                : ''
            const isWide = f.span === 2
            const isFull = f.span === 3

            return (
              <div
                key={f.title}
                className={`relative bg-slate-900 border border-white/[0.07] rounded-2xl p-6 hover:border-white/[0.14] transition-colors overflow-hidden ${spanClass}`}
                style={{ background: `linear-gradient(135deg, ${f.glow} 0%, rgba(15,23,42,0) 60%)` }}
              >
                {isFull ? (
                  /* Full-width horizontal layout for Progress */
                  <div className="flex items-start gap-6">
                    <div className={`text-4xl shrink-0 ${f.iconColor}`}>{f.icon}</div>
                    <div className="flex-1 min-w-0">
                      <h3 className="text-base font-bold text-white mb-1">{f.title}</h3>
                      <p className="text-sm text-slate-400 leading-relaxed">{f.description}</p>
                    </div>
                    {/* Decorative progress bars */}
                    <div className="hidden sm:flex flex-col gap-2 shrink-0 w-40">
                      {[['System Design', '85'], ['Algorithms', '60'], ['Behavioral', '45']].map(([label, pct]) => (
                        <div key={label}>
                          <div className="flex justify-between text-[10px] text-slate-500 mb-1">
                            <span>{label}</span><span>{pct}%</span>
                          </div>
                          <div className="h-1 bg-white/[0.06] rounded-full overflow-hidden">
                            <div
                              className="h-full rounded-full"
                              style={{ width: `${pct}%`, background: f.glow.replace('0.07', '0.8') }}
                            />
                          </div>
                        </div>
                      ))}
                    </div>
                  </div>
                ) : isWide ? (
                  /* 2-col layout for Workspaces */
                  <>
                    <div className={`text-4xl mb-4 ${f.iconColor}`}>{f.icon}</div>
                    <h3 className="text-base font-bold text-white mb-2">{f.title}</h3>
                    <p className="text-sm text-slate-400 leading-relaxed mb-5">{f.description}</p>
                    {f.chips && (
                      <div className="flex flex-wrap gap-2">
                        {f.chips.map((chip) => (
                          <span
                            key={chip}
                            className="text-xs px-3 py-1 rounded-full border"
                            style={{
                              background: f.glow.replace('0.07', '0.15'),
                              borderColor: f.glow.replace('rgba', 'rgba').replace('0.07', '0.3'),
                              color: '#94a3b8',
                            }}
                          >
                            {chip}
                          </span>
                        ))}
                      </div>
                    )}
                  </>
                ) : (
                  /* Standard 1-col card */
                  <>
                    <div className={`text-3xl mb-4 ${f.iconColor}`}>{f.icon}</div>
                    <h3 className="text-sm font-bold text-white mb-2">{f.title}</h3>
                    <p className="text-sm text-slate-400 leading-relaxed">{f.description}</p>
                  </>
                )}
              </div>
            )
          })}
        </div>
      </section>

      {/* Bottom CTA */}
      <section className="px-6 pb-20">
        <div
          className="relative max-w-3xl mx-auto rounded-2xl p-10 text-center overflow-hidden"
          style={{
            background:
              'linear-gradient(135deg, rgba(99,102,241,0.18) 0%, rgba(168,85,247,0.12) 100%)',
            border: '1px solid rgba(99,102,241,0.25)',
          }}
        >
          {/* inner glow */}
          <div
            className="absolute inset-0 pointer-events-none rounded-2xl"
            style={{
              background:
                'radial-gradient(ellipse 60% 50% at 50% 0%, rgba(99,102,241,0.15), transparent 70%)',
            }}
          />
          <h2 className="relative text-2xl sm:text-3xl font-bold mb-3">
            Start preparing smarter
          </h2>
          <p className="relative text-slate-400 text-sm mb-8 max-w-sm mx-auto">
            Free to use. No credit card needed. Set up your first workspace in under a minute.
          </p>
          <Link
            to="/register"
            className="relative inline-block bg-indigo-600 hover:bg-indigo-500 text-white font-semibold px-8 py-3 rounded-xl text-sm transition-all"
            style={{ boxShadow: '0 0 32px rgba(99,102,241,0.45)' }}
          >
            Get started free →
          </Link>
        </div>
      </section>

      {/* Footer */}
      <footer className="border-t border-white/[0.06] py-6 text-center text-xs text-slate-600">
        PrepSpace · Built for focused preparation
      </footer>

      <style>{`
        @keyframes pulse {
          0%, 100% { opacity: 1; }
          50% { opacity: 0.4; }
        }
      `}</style>
    </div>
  )
}

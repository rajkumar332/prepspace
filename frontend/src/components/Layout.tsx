import { Link, useNavigate, useLocation } from 'react-router-dom'
import { useAuthStore } from '../store/authStore'
import { authApi } from '../api/auth'

interface Props {
  children: React.ReactNode
}

export function Layout({ children }: Props) {
  const { user, clearUser } = useAuthStore()
  const navigate = useNavigate()
  const location = useLocation()

  const handleLogout = async () => {
    try {
      await authApi.logout()
    } finally {
      clearUser()
      navigate('/login')
    }
  }

  return (
    <div className="min-h-screen bg-gray-50">
      <nav className="bg-white border-b border-gray-200 px-6 py-4 flex items-center justify-between">
        <Link to="/dashboard" className="text-xl font-bold text-indigo-600">
          PrepSpace
        </Link>
        {user && (
          <div className="flex items-center gap-4">
            <Link to="/dashboard" className={`text-sm ${location.pathname === '/dashboard' ? 'text-indigo-600 font-medium' : 'text-gray-500 hover:text-gray-700'}`}>
              Workspaces
            </Link>
            <Link to="/search" className={`text-sm ${location.pathname === '/search' ? 'text-indigo-600 font-medium' : 'text-gray-500 hover:text-gray-700'}`}>
              Search
            </Link>
            <span className="text-sm text-gray-600">{user.displayName}</span>
            <button
              onClick={handleLogout}
              className="text-sm text-gray-500 hover:text-gray-700"
            >
              Logout
            </button>
          </div>
        )}
      </nav>
      <main className="max-w-5xl mx-auto px-6 py-8">{children}</main>
    </div>
  )
}

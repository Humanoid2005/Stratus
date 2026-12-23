import { AppShell } from './components/layout/AppShell'
import { useAuth } from './context/authContext'
import { AuthPage } from './pages/AuthPage'

function App() {
  const { user, loading } = useAuth()
  if (loading) {
    return <p className="p-8 text-sm text-slate-500">Loading…</p>
  }
  return user ? <AppShell /> : <AuthPage />
}

export default App

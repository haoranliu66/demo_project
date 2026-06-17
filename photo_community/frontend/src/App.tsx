import { useEffect } from 'react'
import { Toaster } from 'react-hot-toast'
import { Navigate, Route, Routes } from 'react-router-dom'
import './App.css'
import { AuthRoute } from './components/AuthRoute'
import { Header } from './components/Header'
import { useAuthStore } from './stores/useAuthStore'
import { useEconomyStore } from './stores/useEconomyStore'
import { CreatePost } from './pages/CreatePost'
import { Dashboard } from './pages/Dashboard'
import { Login } from './pages/Login'
import { ManualTest } from './pages/ManualTest'
import { MyPosts } from './pages/MyPosts'
import { PostDetail } from './pages/PostDetail'
import { PublicPosts } from './pages/PublicPosts'
import { Register } from './pages/Register'

function App() {
  const token = useAuthStore((state) => state.token)
  const fetchCurrentBalance = useEconomyStore(
    (state) => state.fetchCurrentBalance,
  )

  useEffect(() => {
    if (token) {
      void fetchCurrentBalance()
    }
  }, [fetchCurrentBalance, token])

  return (
    <div className="app-shell">
      <Header />
      <Routes>
        <Route path="/" element={<Navigate to="/posts/public" replace />} />
        <Route path="/login" element={<Login />} />
        <Route path="/register" element={<Register />} />
        <Route path="/posts/public" element={<PublicPosts />} />
        <Route element={<AuthRoute />}>
          <Route path="/dashboard" element={<Dashboard />} />
          <Route path="/dev/manual-test" element={<ManualTest />} />
          <Route path="/devtools" element={<Navigate to="/dev/manual-test" replace />} />
          <Route path="/posts/new" element={<CreatePost />} />
          <Route path="/posts/me" element={<MyPosts />} />
          <Route path="/posts/:postId" element={<PostDetail />} />
        </Route>
      </Routes>
      <Toaster position="top-right" />
    </div>
  )
}

export default App

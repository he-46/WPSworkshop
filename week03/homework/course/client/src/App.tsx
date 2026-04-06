import { useState, useEffect } from 'react'
import { ConfigProvider, App as AntdApp, theme, Spin } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom'
import { AuthProvider } from './context/AuthContext'
import MainLayout from './layouts/MainLayout'
import LoginPage from './pages/LoginPage'
import DashboardPage from './pages/DashboardPage'
import CoursesPage from './pages/CoursesPage'
import StudentsPage from './pages/StudentsPage'
import SummaryPage from './pages/SummaryPage'
import './index.css'

function App() {
  const [isDark, setIsDark] = useState(false)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    // 模拟初始化加载
    const timer = setTimeout(() => {
      setLoading(false)
    }, 500)
    return () => clearTimeout(timer)
  }, [])

  if (loading) {
    return (
      <div className="flex items-center justify-center h-screen">
        <Spin size="large" tip="加载中..." />
      </div>
    )
  }

  return (
    <ConfigProvider
      locale={zhCN}
      theme={{
        algorithm: isDark ? theme.darkAlgorithm : theme.defaultAlgorithm,
        token: {
          colorPrimary: '#1677ff',
          borderRadius: 6,
        },
        components: {
          Button: {
            borderRadius: 6,
          },
          Card: {
            borderRadiusLG: 8,
          },
          Table: {
            headerBg: '#fafafa',
            headerBorderRadius: 0,
          },
        },
      }}
    >
      <AntdApp>
        <Router>
          <AuthProvider>
            <Routes>
              <Route path="/login" element={<LoginPage />} />
              <Route path="/" element={<MainLayout isDark={isDark} setIsDark={setIsDark} />}>
                <Route index element={<DashboardPage />} />
                <Route path="courses" element={<CoursesPage />} />
                <Route path="students" element={<StudentsPage />} />
                <Route path="summary" element={<SummaryPage />} />
                <Route path="*" element={<Navigate to="/" replace />} />
              </Route>
            </Routes>
          </AuthProvider>
        </Router>
      </AntdApp>
    </ConfigProvider>
  )
}

export default App

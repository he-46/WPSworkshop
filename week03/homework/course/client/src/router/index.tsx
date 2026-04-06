import { lazy, Suspense } from 'react'
import { createBrowserRouter } from 'react-router-dom'
import { Spin } from 'antd'

// 懒加载页面组件
const DashboardPage = lazy(() => import('../pages/DashboardPage'))
const CoursesPage = lazy(() => import('../pages/CoursesPage'))
const StudentsPage = lazy(() => import('../pages/StudentsPage'))
const SummaryPage = lazy(() => import('../pages/SummaryPage'))
const LoginPage = lazy(() => import('../pages/LoginPage'))

// 加载中组件
const Loading = () => (
  <div className="flex items-center justify-center h-64">
    <Spin size="large" tip="加载中..." />
  </div>
)

// 路由配置
export const router = createBrowserRouter([
  {
    path: '/login',
    element: (
      <Suspense fallback={<Loading />}>
        <LoginPage />
      </Suspense>
    ),
  },
  {
    path: '/',
    element: <div>主布局由MainLayout组件处理</div>, // 实际由MainLayout处理
    children: [
      {
        index: true,
        element: (
          <Suspense fallback={<Loading />}>
            <DashboardPage />
          </Suspense>
        ),
      },
      {
        path: 'courses',
        element: (
          <Suspense fallback={<Loading />}>
            <CoursesPage />
          </Suspense>
        ),
      },
      {
        path: 'students',
        element: (
          <Suspense fallback={<Loading />}>
            <StudentsPage />
          </Suspense>
        ),
      },
      {
        path: 'summary',
        element: (
          <Suspense fallback={<Loading />}>
            <SummaryPage />
          </Suspense>
        ),
      },
    ],
  },
])

// 路由组件映射（用于MainLayout中的菜单）
export const routeComponents = {
  '/': DashboardPage,
  '/courses': CoursesPage,
  '/students': StudentsPage,
  '/summary': SummaryPage,
}

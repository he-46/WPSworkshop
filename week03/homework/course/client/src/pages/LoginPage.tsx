import React, { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Form, Input, Button, Card, Typography, message, Divider } from 'antd'
import { UserOutlined, LockOutlined } from '@ant-design/icons'
import { useAuth } from '../context/AuthContext'

const { Title, Text } = Typography

const LoginPage: React.FC = () => {
  const [loading, setLoading] = useState(false)
  const { login } = useAuth()
  const navigate = useNavigate()

  const onFinish = async (values: { username: string; password: string }) => {
    setLoading(true)
    try {
      const success = await login(values.username, values.password)
      if (success) {
        message.success('登录成功')
        navigate('/')
      }
    } catch (error) {
      console.error('登录失败:', error)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-gradient-to-br from-blue-50 to-indigo-50">
      <Card 
        className="w-full max-w-sm shadow-xl rounded-2xl border-0"
        bodyStyle={{ padding: '40px 32px' }}
      >
        <div className="text-center mb-10">
          <div className="mb-4">
            <div className="inline-flex items-center justify-center w-16 h-16 bg-gradient-to-r from-blue-500 to-indigo-600 rounded-2xl shadow-lg mb-4">
              <svg className="w-8 h-8 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M12 14l9-5-9-5-9 5 9 5z"></path>
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M12 14l9-5-9-5-9 5 9 5z" opacity="0.5"></path>
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M12 14v6l9-5M12 20l-9-5"></path>
              </svg>
            </div>
            <Title level={2} className="mb-2 text-gray-800">在线学习管理平台</Title>
            <Text type="secondary" className="text-gray-500">欢迎回来，请登录您的账户</Text>
          </div>
        </div>
        
        <Form
          name="login"
          initialValues={{ username: 'admin', password: 'admin123' }}
          onFinish={onFinish}
          layout="vertical"
          size="large"
        >
          <Form.Item
            name="username"
            label="用户名"
            rules={[
              { required: true, message: '请输入用户名' },
              { min: 3, message: '用户名至少3个字符' },
            ]}
            className="mb-6"
          >
            <Input
              prefix={<UserOutlined className="text-gray-400" />}
              placeholder="请输入用户名"
              className="h-12 rounded-lg border-gray-300 hover:border-blue-400 focus:border-blue-500"
              style={{ fontSize: '16px' }}
            />
          </Form.Item>

          <Form.Item
            name="password"
            label="密码"
            rules={[
              { required: true, message: '请输入密码' },
              { min: 6, message: '密码至少6个字符' },
            ]}
            className="mb-8"
          >
            <Input.Password
              prefix={<LockOutlined className="text-gray-400" />}
              placeholder="请输入密码"
              className="h-12 rounded-lg border-gray-300 hover:border-blue-400 focus:border-blue-500"
              style={{ fontSize: '16px' }}
            />
          </Form.Item>

          <Form.Item className="mb-6">
            <Button
              type="primary"
              htmlType="submit"
              loading={loading}
              block
              size="large"
              className="h-12 rounded-lg text-base font-medium shadow-md hover:shadow-lg transition-all duration-300 bg-gradient-to-r from-blue-500 to-indigo-600 border-0"
            >
              登录
            </Button>
          </Form.Item>

          <Divider className="my-6">
            <Text type="secondary" className="text-xs">测试账号</Text>
          </Divider>

          <div className="text-center">
            <div className="inline-block bg-blue-50 rounded-lg px-4 py-3">
              <Text type="secondary" className="text-sm">
                <span className="font-medium text-blue-600">admin</span> / <span className="font-medium text-blue-600">admin123</span>
              </Text>
            </div>
          </div>
        </Form>
      </Card>
    </div>
  )
}

export default LoginPage

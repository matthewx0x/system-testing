import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import {
  Button,
  Card,
  Descriptions,
  Layout,
  Space,
  Tag,
  Typography,
} from 'antd'
import { useAuth } from '../auth/AuthContext'

const { Header, Content } = Layout

export default function HomePage() {
  const { user, logout } = useAuth()
  const navigate = useNavigate()
  const [loggingOut, setLoggingOut] = useState(false)

  if (!user) {
    return null
  }

  const handleLogout = async () => {
    setLoggingOut(true)
    try {
      await logout()
      navigate('/login', { replace: true })
    } finally {
      setLoggingOut(false)
    }
  }

  return (
    <Layout className="app-layout">
      <Header className="app-header">
        <Typography.Title level={4} className="app-title">
          System Demo
        </Typography.Title>
        <Space>
          <Typography.Text>{user.email}</Typography.Text>
          <Button onClick={handleLogout} loading={loggingOut}>
            Logout
          </Button>
        </Space>
      </Header>

      <Content className="app-content">
        <Card title="Welcome">
          <Typography.Paragraph>
            You are signed in. This page is protected — unauthenticated users
            are redirected to login.
          </Typography.Paragraph>

          <Descriptions column={1} bordered size="small">
            <Descriptions.Item label="Name">
              {user.name || '—'}
            </Descriptions.Item>
            <Descriptions.Item label="Email">{user.email}</Descriptions.Item>
            <Descriptions.Item label="Role">
              <Tag color={user.role === 'admin' ? 'blue' : 'default'}>
                {user.role}
              </Tag>
            </Descriptions.Item>
            <Descriptions.Item label="User ID">{user.id}</Descriptions.Item>
          </Descriptions>
        </Card>
      </Content>
    </Layout>
  )
}

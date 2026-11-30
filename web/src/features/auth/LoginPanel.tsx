import { Alert, Button, Card, Form, Input, Space, Typography } from 'antd'
import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api } from '../../api/client'
import { useAuth } from './AuthContext'
import { ROLE_HOME } from './types'
import styles from './LoginPanel.module.css'

type Mode = 'login' | 'register'

export function LoginPanel() {
  const { login, register, session } = useAuth()
  const navigate = useNavigate()
  const [mode, setMode] = useState<Mode>('login')
  const [allowRegister, setAllowRegister] = useState(false)
  const [oidcURL, setOidcURL] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [form] = Form.useForm<{ username: string; password: string; displayName?: string }>()

  useEffect(() => {
    api
      .get<{ allow_register: boolean; oidc_enabled?: boolean; oidc_login_url?: string }>('/api/auth/config')
      .then((c) => {
        setAllowRegister(!!c.allow_register)
        setOidcURL(c.oidc_enabled && c.oidc_login_url ? c.oidc_login_url : null)
      })
      .catch(() => setAllowRegister(false))
  }, [])

  useEffect(() => {
    if (session) navigate(ROLE_HOME[session.role], { replace: true })
  }, [session, navigate])

  async function onFinish(values: { username: string; password: string; displayName?: string }) {
    setBusy(true)
    setError(null)
    try {
      if (mode === 'login') {
        await login(values.username.trim(), values.password)
      } else {
        await register(values.username.trim(), values.password, values.displayName?.trim() || undefined)
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : '操作失败')
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className={styles.wrap}>
      <Card title="聚合平台" style={{ maxWidth: 420, width: '100%' }}>
        <Typography.Paragraph type="secondary">
          {mode === 'login' ? '使用账号密码登录控制台。' : '创建用户账号（自助注册）。'}
        </Typography.Paragraph>
        {allowRegister ? (
          <Space style={{ marginBottom: 16 }}>
            <Button type={mode === 'login' ? 'primary' : 'default'} onClick={() => setMode('login')}>
              登录
            </Button>
            <Button type={mode === 'register' ? 'primary' : 'default'} onClick={() => setMode('register')}>
              注册
            </Button>
          </Space>
        ) : null}
        {error ? <Alert type="error" showIcon message={error} style={{ marginBottom: 16 }} /> : null}
        <Form form={form} layout="vertical" onFinish={(v) => void onFinish(v)}>
          <Form.Item name="username" label="用户名" rules={[{ required: true, message: '请输入用户名' }]}>
            <Input autoComplete="username" />
          </Form.Item>
          {mode === 'register' ? (
            <Form.Item name="displayName" label="显示名（可选）">
              <Input />
            </Form.Item>
          ) : null}
          <Form.Item name="password" label="密码" rules={[{ required: true, message: '请输入密码' }]}>
            <Input.Password autoComplete={mode === 'login' ? 'current-password' : 'new-password'} />
          </Form.Item>
          <Button type="primary" htmlType="submit" block loading={busy}>
            {mode === 'login' ? '登录' : '注册并进入'}
          </Button>
        </Form>
        {oidcURL ? (
          <Typography.Paragraph style={{ marginTop: 16 }}>
            <a href={oidcURL}>使用企业 OIDC 登录</a>
          </Typography.Paragraph>
        ) : null}
        <Typography.Paragraph type="secondary" style={{ marginTop: 16, marginBottom: 0 }}>
          演示：admin / admin-demo（管理）；user / user-demo（用户）
          {!allowRegister ? ' · 当前未开放注册' : ''}
        </Typography.Paragraph>
      </Card>
    </div>
  )
}

import { Alert, Button, Card, Col, Form, Input, Row, Statistic, Typography, message } from 'antd'
import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import type { ConsoleUser } from '../auth/types'
import { ROLE_LABEL } from '../auth/types'

export function ProfilePanel() {
  const [user, setUser] = useState<ConsoleUser | null>(null)
  const [busy, setBusy] = useState(false)
  const [profileForm] = Form.useForm<{ display_name: string; password?: string }>()
  const [redeemForm] = Form.useForm<{ code: string }>()

  function reloadMe() {
    api
      .get<ConsoleUser>('/api/auth/me')
      .then((u) => {
        setUser(u)
        profileForm.setFieldsValue({ display_name: u.display_name })
      })
      .catch((err: Error) => message.error(err.message))
  }

  useEffect(() => {
    reloadMe()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  async function onSave(values: { display_name: string; password?: string }) {
    setBusy(true)
    try {
      const body: { display_name?: string; password?: string } = { display_name: values.display_name }
      if (values.password) body.password = values.password
      const next = await api.patch<ConsoleUser>('/api/auth/me', body)
      setUser(next)
      profileForm.setFieldsValue({ password: undefined })
      message.success('已保存')
    } catch (err) {
      message.error(err instanceof Error ? err.message : '保存失败')
    } finally {
      setBusy(false)
    }
  }

  async function onRedeem(values: { code: string }) {
    setBusy(true)
    try {
      await api.post('/api/tenant/wallet/redeem', { code: values.code.trim() })
      redeemForm.resetFields()
      message.success('兑换成功')
      reloadMe()
    } catch (err) {
      message.error(err instanceof Error ? err.message : '兑换失败')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card title="个人中心">
      <Typography.Paragraph type="secondary">查看余额与账号资料。</Typography.Paragraph>
      {user ? (
        <Row gutter={16} style={{ marginBottom: 24 }}>
          <Col span={6}>
            <Statistic title="用户名" value={user.username} />
          </Col>
          <Col span={6}>
            <Statistic title="角色" value={ROLE_LABEL[user.role] ?? user.role} />
          </Col>
          <Col span={6}>
            <Statistic title="租户" value={user.tenant_id} />
          </Col>
          <Col span={6}>
            <Statistic title="余额" value={`${user.currency} ${(user.balance_micro / 1_000_000).toFixed(2)}`} />
          </Col>
        </Row>
      ) : (
        <Alert type="info" message="加载中…" showIcon style={{ marginBottom: 16 }} />
      )}
      <Form form={profileForm} layout="vertical" onFinish={(v) => void onSave(v)} style={{ maxWidth: 420 }}>
        <Form.Item name="display_name" label="显示名">
          <Input />
        </Form.Item>
        <Form.Item name="password" label="新密码（留空不改）">
          <Input.Password autoComplete="new-password" />
        </Form.Item>
        <Button type="primary" htmlType="submit" loading={busy}>
          保存
        </Button>
      </Form>
      {user?.role === 'user' ? (
        <Form form={redeemForm} layout="inline" onFinish={(v) => void onRedeem(v)} style={{ marginTop: 24 }}>
          <Form.Item name="code" rules={[{ required: true, message: '请输入充值码' }]}>
            <Input placeholder="充值码" />
          </Form.Item>
          <Form.Item>
            <Button htmlType="submit" loading={busy}>
              兑换
            </Button>
          </Form.Item>
        </Form>
      ) : null}
    </Card>
  )
}
import { Button, Card, Form, Input, InputNumber, Select, Space, Table, Tag, Typography, message } from 'antd'
import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import type { ConsoleUser, Role } from '../auth/types'
import { ROLE_LABEL } from '../auth/types'

export function UserList() {
  const [rows, setRows] = useState<ConsoleUser[]>([])
  const [busy, setBusy] = useState(false)
  const [form] = Form.useForm<{
    username: string
    password: string
    display_name?: string
    role: Role
    project_id?: string
    balance: number
  }>()

  function load() {
    api
      .get<ConsoleUser[]>('/api/admin/users')
      .then(setRows)
      .catch((err: Error) => message.error(err.message))
  }

  useEffect(() => {
    load()
  }, [])

  async function onCreate(values: {
    username: string
    password: string
    display_name?: string
    role: Role
    project_id?: string
    balance: number
  }) {
    setBusy(true)
    try {
      await api.post('/api/admin/users', {
        username: values.username.trim(),
        password: values.password,
        display_name: values.display_name?.trim() || values.username.trim(),
        role: values.role,
        project_id: values.project_id?.trim() || undefined,
        balance_micro: Math.round(Number(values.balance || 0) * 1_000_000),
      })
      form.resetFields()
      message.success('已创建')
      load()
    } catch (err) {
      message.error(err instanceof Error ? err.message : '创建失败')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card title="用户管理">
      <Typography.Paragraph type="secondary">创建用户、启停账号、查看余额；可绑 project_id 作为项目子账号。</Typography.Paragraph>
      <Form
        form={form}
        layout="inline"
        initialValues={{ role: 'user', balance: 0 }}
        onFinish={(v) => void onCreate(v)}
        style={{ marginBottom: 24, rowGap: 12 }}
      >
        <Form.Item name="username" rules={[{ required: true }]}>
          <Input placeholder="用户名" />
        </Form.Item>
        <Form.Item name="password" rules={[{ required: true }]}>
          <Input.Password placeholder="密码" />
        </Form.Item>
        <Form.Item name="display_name">
          <Input placeholder="显示名" />
        </Form.Item>
        <Form.Item name="role">
          <Select
            style={{ width: 120 }}
            options={[
              { value: 'user', label: '用户' },
              { value: 'admin', label: '管理员' },
            ]}
          />
        </Form.Item>
        <Form.Item name="project_id">
          <Input placeholder="项目 ID（可选）" />
        </Form.Item>
        <Form.Item name="balance">
          <InputNumber min={0} placeholder="初始余额（元）" />
        </Form.Item>
        <Form.Item>
          <Button type="primary" htmlType="submit" loading={busy}>
            创建用户
          </Button>
        </Form.Item>
      </Form>
      <Table
        rowKey="id"
        dataSource={rows}
        pagination={false}
        locale={{ emptyText: '暂无用户' }}
        columns={[
          {
            title: '用户名',
            render: (_: unknown, u: ConsoleUser) => (
              <Space direction="vertical" size={0}>
                <Typography.Text strong>{u.display_name || u.username}</Typography.Text>
                <Typography.Text code type="secondary">
                  {u.username}
                </Typography.Text>
              </Space>
            ),
          },
          { title: '角色', dataIndex: 'role', render: (r: Role) => ROLE_LABEL[r] ?? r },
          { title: '租户', dataIndex: 'tenant_id', render: (id: string) => <Typography.Text code>{id}</Typography.Text> },
          {
            title: '项目',
            dataIndex: 'project_id',
            render: (id?: string) => (id ? <Typography.Text code>{id}</Typography.Text> : '—'),
          },
          {
            title: '余额',
            render: (_: unknown, u: ConsoleUser) => `${u.currency} ${(u.balance_micro / 1_000_000).toFixed(2)}`,
          },
          {
            title: '状态',
            dataIndex: 'status',
            render: (s: string) => <Tag color={s === 'active' ? 'success' : 'default'}>{s}</Tag>,
          },
          {
            title: '操作',
            render: (_: unknown, u: ConsoleUser) => (
              <Space>
                <Button
                  type="link"
                  onClick={() =>
                    void api
                      .patch(`/api/admin/users/${u.id}`, {
                        status: u.status === 'active' ? 'disabled' : 'active',
                      })
                      .then(load)
                      .catch((err: Error) => message.error(err.message))
                  }
                >
                  {u.status === 'active' ? '停用' : '启用'}
                </Button>
                <Button
                  type="link"
                  onClick={() =>
                    void api
                      .post(`/api/admin/users/${u.id}/adjust`, { delta_micro: 10_000_000, note: 'console' })
                      .then(load)
                  }
                >
                  +10
                </Button>
                <Button
                  type="link"
                  onClick={() =>
                    void api
                      .post(`/api/admin/users/${u.id}/adjust`, { delta_micro: -10_000_000, note: 'console' })
                      .then(load)
                  }
                >
                  -10
                </Button>
              </Space>
            ),
          },
        ]}
      />
    </Card>
  )
}

import { Button, Card, Form, Input, InputNumber, Modal, Table, Typography, message } from 'antd'
import { useCallback, useEffect, useState } from 'react'
import { api } from '../../api/client'
import type { Project } from '../../types/api'

export function ProjectList() {
  const [projects, setProjects] = useState<Project[]>([])
  const [loading, setLoading] = useState(false)
  const [creating, setCreating] = useState(false)
  const [form] = Form.useForm<{ name: string; max_requests?: number; max_tokens?: number }>()

  const load = useCallback(() => {
    setLoading(true)
    api
      .get<Project[]>('/api/tenant/projects')
      .then(setProjects)
      .catch((err: Error) => message.error(err.message))
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  async function onCreate() {
    const values = await form.validateFields()
    await api.post<Project>('/api/tenant/projects', {
      name: values.name.trim() || '未命名项目',
      max_requests: Number(values.max_requests) || 0,
      max_tokens: Number(values.max_tokens) || 0,
    })
    setCreating(false)
    form.resetFields()
    message.success('已创建')
    load()
  }

  return (
    <>
      <Card
        title="项目"
        extra={
          <Button
            type="primary"
            onClick={() => {
              form.setFieldsValue({ name: '新项目', max_requests: 0, max_tokens: 0 })
              setCreating(true)
            }}
          >
            创建项目
          </Button>
        }
      >
        <Typography.Paragraph type="secondary">项目维度配额与成本归集。创建 Key 时可绑定项目。</Typography.Paragraph>
        <Table
          rowKey="id"
          loading={loading}
          dataSource={projects}
          pagination={false}
          locale={{ emptyText: '尚无项目' }}
          columns={[
            { title: '名称', dataIndex: 'name' },
            { title: 'ID', dataIndex: 'id', render: (id: string) => <Typography.Text code>{id}</Typography.Text> },
            {
              title: '请求上限',
              dataIndex: 'max_requests',
              render: (v: number) => (v ? v : '不限'),
            },
            {
              title: 'Token 上限',
              dataIndex: 'max_tokens',
              render: (v: number) => (v ? v : '不限'),
            },
          ]}
        />
      </Card>

      <Modal title="创建项目" open={creating} onCancel={() => setCreating(false)} onOk={() => void onCreate()}>
        <Form form={form} layout="vertical">
          <Form.Item name="name" label="名称" rules={[{ required: true }]}>
            <Input />
          </Form.Item>
          <Form.Item name="max_requests" label="请求上限（0=不限）">
            <InputNumber min={0} style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item name="max_tokens" label="Token 上限（0=不限）">
            <InputNumber min={0} style={{ width: '100%' }} />
          </Form.Item>
        </Form>
      </Modal>
    </>
  )
}

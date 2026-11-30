import { Button, Card, Form, Input, InputNumber, Modal, Select, Space, Table, Typography, message } from 'antd'
import { useCallback, useEffect, useState } from 'react'
import { api } from '../../api/client'
import type { Department, Project } from '../../types/api'

export function ProjectList() {
  const [projects, setProjects] = useState<Project[]>([])
  const [departments, setDepartments] = useState<Department[]>([])
  const [loading, setLoading] = useState(false)
  const [creating, setCreating] = useState(false)
  const [creatingDept, setCreatingDept] = useState(false)
  const [form] = Form.useForm<{ name: string; department_id?: string; max_requests?: number; max_tokens?: number }>()
  const [deptForm] = Form.useForm<{ name: string; max_requests?: number; max_tokens?: number }>()

  const load = useCallback(() => {
    setLoading(true)
    Promise.all([
      api.get<Project[]>('/api/tenant/projects'),
      api.get<Department[]>('/api/tenant/departments').catch(() => [] as Department[]),
    ])
      .then(([ps, ds]) => {
        setProjects(ps)
        setDepartments(ds)
      })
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
      department_id: values.department_id || '',
      max_requests: Number(values.max_requests) || 0,
      max_tokens: Number(values.max_tokens) || 0,
    })
    setCreating(false)
    form.resetFields()
    message.success('已创建')
    load()
  }

  async function onCreateDept() {
    const values = await deptForm.validateFields()
    await api.post<Department>('/api/tenant/departments', {
      name: values.name.trim() || '部门',
      max_requests: Number(values.max_requests) || 0,
      max_tokens: Number(values.max_tokens) || 0,
    })
    setCreatingDept(false)
    deptForm.resetFields()
    message.success('部门已创建')
    load()
  }

  return (
    <>
      <Card
        title="部门"
        style={{ marginBottom: 16 }}
        extra={
          <Button
            onClick={() => {
              deptForm.setFieldsValue({ name: '新部门' })
              setCreatingDept(true)
            }}
          >
            创建部门
          </Button>
        }
      >
        <Typography.Paragraph type="secondary">部门用于子账号与项目作用域过滤。</Typography.Paragraph>
        <Table
          rowKey="id"
          size="small"
          loading={loading}
          dataSource={departments}
          pagination={false}
          locale={{ emptyText: '暂无部门' }}
          columns={[
            { title: '名称', dataIndex: 'name' },
            { title: 'ID', dataIndex: 'id', render: (id: string) => <Typography.Text code>{id}</Typography.Text> },
            {
              title: '请求上限',
              dataIndex: 'max_requests',
              render: (v?: number) => (v ? v : '不限'),
            },
            {
              title: 'Token 上限',
              dataIndex: 'max_tokens',
              render: (v?: number) => (v ? v : '不限'),
            },
          ]}
        />
      </Card>

      <Card
        title="项目"
        extra={
          <Space>
            <Button
              type="primary"
              onClick={() => {
                form.setFieldsValue({ name: '新项目', max_requests: 0, max_tokens: 0, department_id: undefined })
                setCreating(true)
              }}
            >
              创建项目
            </Button>
          </Space>
        }
      >
        <Typography.Paragraph type="secondary">项目维度配额与成本归集。创建 Key 时可绑定项目。</Typography.Paragraph>
        <Table
          rowKey="id"
          loading={loading}
          dataSource={projects}
          pagination={false}
          locale={{ emptyText: '暂无项目' }}
          columns={[
            { title: '名称', dataIndex: 'name' },
            { title: 'ID', dataIndex: 'id', render: (id: string) => <Typography.Text code>{id}</Typography.Text> },
            {
              title: '部门',
              dataIndex: 'department_id',
              render: (id: string) => id || '—',
            },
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
          <Form.Item name="department_id" label="部门">
            <Select
              allowClear
              options={departments.map((d) => ({ value: d.id, label: d.name }))}
              placeholder="可选"
            />
          </Form.Item>
          <Form.Item name="max_requests" label="请求上限（0=不限）">
            <InputNumber min={0} style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item name="max_tokens" label="Token 上限（0=不限）">
            <InputNumber min={0} style={{ width: '100%' }} />
          </Form.Item>
        </Form>
      </Modal>

      <Modal title="创建部门" open={creatingDept} onCancel={() => setCreatingDept(false)} onOk={() => void onCreateDept()}>
        <Form form={deptForm} layout="vertical">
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

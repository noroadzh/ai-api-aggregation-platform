import { Button, Card, DatePicker, Form, Input, InputNumber, Modal, Select, Space, Table, Tag, Typography, message } from 'antd'
import type { Dayjs } from 'dayjs'
import dayjs from 'dayjs'
import { useCallback, useEffect, useState } from 'react'
import { api } from '../../api/client'
import type { ApiKey, Project } from '../../types/api'

type KeyFormValues = {
  name: string
  project_id?: string
  max_requests?: number | null
  max_tokens?: number | null
  max_amount_micro?: number | null
  allowed_models?: string
  allowed_ips?: string
  expires_at?: Dayjs | null
  status?: 'active' | 'disabled'
}

function splitCSV(s?: string): string[] {
  if (!s) return []
  return s
    .split(/[,，\s]+/)
    .map((x) => x.trim())
    .filter(Boolean)
}

function formatMicro(n: number): string {
  return (n / 1_000_000).toFixed(4)
}

function statusTag(status: string) {
  if (status === 'active') return <Tag color="success">有效</Tag>
  if (status === 'disabled') return <Tag color="warning">已停用</Tag>
  return <Tag>已吊销</Tag>
}

export function ApiKeyList() {
  const [keys, setKeys] = useState<ApiKey[]>([])
  const [projects, setProjects] = useState<Project[]>([])
  const [loading, setLoading] = useState(false)
  const [creating, setCreating] = useState(false)
  const [editing, setEditing] = useState<ApiKey | null>(null)
  const [plaintext, setPlaintext] = useState<string | null>(null)
  const [form] = Form.useForm<KeyFormValues>()

  const load = useCallback(() => {
    setLoading(true)
    Promise.all([
      api.get<ApiKey[]>('/api/tenant/keys'),
      api.get<Project[]>('/api/tenant/projects').catch(() => [] as Project[]),
    ])
      .then(([keyData, projectData]) => {
        setKeys(keyData)
        setProjects(projectData)
      })
      .catch((err: Error) => message.error(err.message))
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  function openCreate() {
    form.setFieldsValue({
      name: '新 Key',
      project_id: undefined,
      max_requests: 0,
      max_tokens: 0,
      max_amount_micro: 0,
      allowed_models: '',
      allowed_ips: '',
      expires_at: null,
      status: 'active',
    })
    setCreating(true)
  }

  function openEdit(key: ApiKey) {
    form.setFieldsValue({
      name: key.name,
      project_id: key.project_id || undefined,
      max_requests: key.max_requests ?? 0,
      max_tokens: key.max_tokens ?? 0,
      max_amount_micro: key.max_amount_micro ?? 0,
      allowed_models: (key.allowed_models ?? []).join(', '),
      allowed_ips: (key.allowed_ips ?? []).join(', '),
      expires_at: key.expires_at ? dayjs(key.expires_at) : null,
      status: key.status === 'disabled' ? 'disabled' : 'active',
    })
    setEditing(key)
  }

  function payloadFromValues(values: KeyFormValues) {
    return {
      name: values.name?.trim() || '未命名 Key',
      project_id: values.project_id || undefined,
      max_requests: Number(values.max_requests) || 0,
      max_tokens: Number(values.max_tokens) || 0,
      max_amount_micro: Number(values.max_amount_micro) || 0,
      allowed_models: splitCSV(values.allowed_models),
      allowed_ips: splitCSV(values.allowed_ips),
      expires_at: values.expires_at ? values.expires_at.toISOString() : undefined,
      status: values.status,
    }
  }

  async function onCreate() {
    const values = await form.validateFields()
    const res = await api.post<{ key: ApiKey; plaintext: string }>('/api/tenant/keys', payloadFromValues(values))
    setPlaintext(res.plaintext)
    setCreating(false)
    load()
  }

  async function onUpdate() {
    if (!editing) return
    const values = await form.validateFields()
    await api.patch(`/api/tenant/keys/${editing.id}`, payloadFromValues(values))
    setEditing(null)
    message.success('已保存')
    load()
  }

  async function onRevoke(id: string) {
    await api.post(`/api/tenant/keys/${id}/revoke`)
    message.success('已吊销')
    load()
  }

  const formFields = (
    <>
      <Form.Item name="name" label="名称" rules={[{ required: true, message: '请输入名称' }]}>
        <Input />
      </Form.Item>
      <Form.Item name="project_id" label="绑定项目">
        <Select
          allowClear
          placeholder="不绑定"
          options={projects.map((p) => ({ value: p.id, label: `${p.name} (${p.id})` }))}
        />
      </Form.Item>
      <Form.Item name="max_requests" label="请求上限（0=不限）">
        <InputNumber min={0} style={{ width: '100%' }} />
      </Form.Item>
      <Form.Item name="max_tokens" label="Token 上限（0=不限）">
        <InputNumber min={0} style={{ width: '100%' }} />
      </Form.Item>
      <Form.Item name="max_amount_micro" label="金额上限 micro（0=不限）">
        <InputNumber min={0} style={{ width: '100%' }} />
      </Form.Item>
      <Form.Item name="allowed_models" label="允许模型（逗号分隔，空=全部）">
        <Input placeholder="gpt-demo, claude-…" />
      </Form.Item>
      <Form.Item name="allowed_ips" label="允许 IP（逗号分隔，空=全部）">
        <Input placeholder="203.0.113.10" />
      </Form.Item>
      <Form.Item name="expires_at" label="过期时间">
        <DatePicker
          showTime={{ format: 'HH:mm' }}
          format="YYYY-MM-DD HH:mm"
          allowClear
          placeholder="选择过期时间"
          style={{ width: '100%' }}
        />
      </Form.Item>
    </>
  )

  return (
    <>
      <Card
        title="API Keys"
        extra={
          <Button type="primary" onClick={openCreate}>
            创建 Key
          </Button>
        }
      >
        <Typography.Paragraph type="secondary">
          每令牌可见用量与额度；可配置模型/IP/过期/启停。明文仅在创建时返回一次。
        </Typography.Paragraph>
        <Table
          rowKey="id"
          loading={loading}
          dataSource={keys}
          pagination={false}
          locale={{ emptyText: '尚无 API Key' }}
          columns={[
            {
              title: '名称',
              dataIndex: 'name',
              render: (name: string, row: ApiKey) => (
                <Space direction="vertical" size={0}>
                  <Typography.Text strong>{name}</Typography.Text>
                  <Typography.Text type="secondary" code>
                    {row.prefix}…
                  </Typography.Text>
                  {row.project_id ? (
                    <Typography.Text type="secondary">项目 {row.project_id}</Typography.Text>
                  ) : null}
                </Space>
              ),
            },
            {
              title: '用量',
              render: (_: unknown, row: ApiKey) => (
                <Typography.Text type="secondary">
                  {row.used_requests ?? 0} 次 · {row.used_tokens ?? 0} tok · {formatMicro(row.used_amount_micro ?? 0)}
                  {row.max_tokens > 0 ? ` / ${row.max_tokens} tok` : ''}
                </Typography.Text>
              ),
            },
            {
              title: '最近使用',
              dataIndex: 'last_used_at',
              render: (v?: string) => (v ? dayjs(v).format('YYYY-MM-DD HH:mm') : '—'),
            },
            {
              title: '状态',
              dataIndex: 'status',
              render: (s: string) => statusTag(s),
            },
            {
              title: '操作',
              render: (_: unknown, row: ApiKey) => (
                <Space>
                  {row.status !== 'revoked' ? (
                    <Button type="link" onClick={() => openEdit(row)}>
                      编辑
                    </Button>
                  ) : null}
                  {row.status === 'active' || row.status === 'disabled' ? (
                    <Button type="link" danger onClick={() => void onRevoke(row.id)}>
                      吊销
                    </Button>
                  ) : null}
                </Space>
              ),
            },
          ]}
        />
      </Card>

      <Modal
        title="创建 API Key"
        open={creating}
        onCancel={() => setCreating(false)}
        onOk={() => void onCreate()}
        destroyOnHidden
      >
        <Form form={form} layout="vertical">
          {formFields}
        </Form>
      </Modal>

      <Modal
        title="编辑令牌"
        open={!!editing}
        onCancel={() => setEditing(null)}
        onOk={() => void onUpdate()}
        destroyOnHidden
      >
        <Form form={form} layout="vertical">
          {formFields}
          <Form.Item name="status" label="状态">
            <Select
              options={[
                { value: 'active', label: '有效' },
                { value: 'disabled', label: '停用' },
              ]}
            />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="请立即复制密钥"
        open={!!plaintext}
        onCancel={() => setPlaintext(null)}
        footer={[
          <Button key="ok" type="primary" onClick={() => setPlaintext(null)}>
            我已保存
          </Button>,
        ]}
      >
        <Typography.Paragraph type="danger">关闭后将无法再次查看明文。</Typography.Paragraph>
        <Typography.Paragraph copyable code>
          {plaintext}
        </Typography.Paragraph>
      </Modal>
    </>
  )
}

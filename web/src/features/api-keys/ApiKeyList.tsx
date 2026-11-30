import { Button, Card, DatePicker, Form, Input, InputNumber, Modal, Progress, Select, Space, Table, Tag, Typography, message } from 'antd'
import type { Dayjs } from 'dayjs'
import dayjs from 'dayjs'
import { useCallback, useEffect, useState } from 'react'
import { api } from '../../api/client'
import { DATE_FMT, dateToExpiryISO, formatDate } from '../../lib/date'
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
      expires_at: dateToExpiryISO(values.expires_at),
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

  async function onRotate(id: string) {
    const res = await api.post<{ key: ApiKey; plaintext: string }>(`/api/tenant/keys/${id}/rotate`)
    setPlaintext(res.plaintext)
    message.success('已轮换；旧密钥在宽限期内仍可用')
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
      <Form.Item name="expires_at" label="过期日期">
        <DatePicker format={DATE_FMT} allowClear placeholder="选择年月日" style={{ width: '100%' }} />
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
          每令牌可见用量与额度；可配置模型/IP/过期/启停/轮换。明文仅在创建或轮换时返回一次；轮换后旧密钥有宽限期。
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
              title: '用量 / 预算',
              render: (_: unknown, row: ApiKey) => {
                const tokPct =
                  row.max_tokens > 0 ? Math.min(100, Math.round(((row.used_tokens ?? 0) / row.max_tokens) * 100)) : 0
                const reqPct =
                  row.max_requests > 0
                    ? Math.min(100, Math.round(((row.used_requests ?? 0) / row.max_requests) * 100))
                    : 0
                const amtPct =
                  row.max_amount_micro > 0
                    ? Math.min(100, Math.round(((row.used_amount_micro ?? 0) / row.max_amount_micro) * 100))
                    : 0
                return (
                  <Space direction="vertical" size={4} style={{ minWidth: 160 }}>
                    <Typography.Text type="secondary">
                      {row.used_requests ?? 0} 次 · {row.used_tokens ?? 0} tok · {formatMicro(row.used_amount_micro ?? 0)}
                    </Typography.Text>
                    {row.max_tokens > 0 ? <Progress percent={tokPct} size="small" format={() => `tok ${tokPct}%`} /> : null}
                    {row.max_requests > 0 ? <Progress percent={reqPct} size="small" format={() => `req ${reqPct}%`} /> : null}
                    {row.max_amount_micro > 0 ? (
                      <Progress percent={amtPct} size="small" format={() => `amt ${amtPct}%`} />
                    ) : null}
                  </Space>
                )
              },
            },
            {
              title: '最近使用',
              dataIndex: 'last_used_at',
              render: (v?: string) => formatDate(v),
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
                  {row.status === 'active' ? (
                    <Button type="link" onClick={() => void onRotate(row.id)}>
                      轮换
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

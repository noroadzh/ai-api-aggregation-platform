import { Button, Card, Form, Input, InputNumber, Modal, Select, Space, Switch, Table, Tag, Typography, message } from 'antd'
import { useCallback, useEffect, useMemo, useState } from 'react'
import { api } from '../../api/client'
import type { Channel } from '../../types/api'

type FormValues = {
  id: string
  name?: string
  provider: string
  base_url: string
  api_key?: string
  weight?: number
  priority?: number
  enabled?: boolean
  group?: string
  capabilities?: string[]
}

export function ChannelList() {
  const [channels, setChannels] = useState<Channel[]>([])
  const [loading, setLoading] = useState(true)
  const [busy, setBusy] = useState(false)
  const [editing, setEditing] = useState(false)
  const [capFilter, setCapFilter] = useState<string | undefined>()
  const [form] = Form.useForm<FormValues>()

  const load = useCallback(() => {
    setLoading(true)
    api
      .get<Channel[]>('/api/admin/channels')
      .then(setChannels)
      .catch((err: Error) => message.error(err.message))
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  const allCaps = useMemo(() => {
    const s = new Set<string>()
    for (const ch of channels) {
      for (const c of ch.capabilities ?? []) s.add(c)
    }
    return [...s].sort()
  }, [channels])

  const filtered = useMemo(() => {
    if (!capFilter) return channels
    return channels.filter((ch) => (ch.capabilities ?? []).includes(capFilter))
  }, [channels, capFilter])

  function resetForm() {
    form.setFieldsValue({
      id: '',
      name: '',
      provider: 'openai',
      base_url: '',
      api_key: '',
      weight: 1,
      priority: 0,
      enabled: true,
      group: 'official',
      capabilities: ['chat'],
    })
    setEditing(false)
  }

  function startEdit(ch: Channel) {
    setEditing(true)
    form.setFieldsValue({
      id: ch.id,
      name: ch.name,
      provider: ch.provider,
      base_url: ch.base_url,
      api_key: '',
      weight: ch.weight,
      priority: ch.priority,
      enabled: ch.enabled,
      group: ch.group || 'official',
      capabilities: ch.capabilities ?? [],
    })
  }

  async function onFinish(values: FormValues) {
    setBusy(true)
    const body = {
      id: values.id.trim(),
      name: (values.name || values.id).trim(),
      provider: values.provider,
      base_url: values.base_url.trim(),
      api_key: values.api_key || '',
      weight: Number(values.weight) || 1,
      priority: Number(values.priority) || 0,
      enabled: values.enabled !== false,
      group: values.group || '',
      capabilities: values.capabilities ?? [],
    }
    try {
      if (editing) {
        await api.put(`/api/admin/channels/${body.id}`, body)
      } else {
        await api.post('/api/admin/channels', body)
      }
      resetForm()
      message.success('已保存')
      load()
    } catch (err) {
      message.error(err instanceof Error ? err.message : '保存失败')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card
      title="渠道"
      extra={
        <Select
          allowClear
          placeholder="按能力筛选"
          style={{ width: 160 }}
          value={capFilter}
          onChange={setCapFilter}
          options={allCaps.map((c) => ({ value: c, label: c }))}
        />
      }
    >
      <Typography.Paragraph type="secondary">
        上游渠道 CRUD；分组（official/relay/backup）参与同优先级调度；能力标签可筛选。密钥仅写入时提交。
      </Typography.Paragraph>
      <Form
        form={form}
        layout="vertical"
        initialValues={{ provider: 'openai', weight: 1, priority: 0, enabled: true, group: 'official', capabilities: ['chat'] }}
        onFinish={(v) => void onFinish(v)}
        style={{ maxWidth: 640, marginBottom: 24 }}
      >
        <Form.Item name="id" label="ID" rules={[{ required: true }]}>
          <Input disabled={editing} />
        </Form.Item>
        <Form.Item name="name" label="名称">
          <Input />
        </Form.Item>
        <Form.Item name="provider" label="供应商" rules={[{ required: true }]}>
          <Select
            options={[
              { value: 'openai', label: 'openai' },
              { value: 'anthropic', label: 'anthropic' },
              { value: 'azure', label: 'azure' },
              { value: 'gemini', label: 'gemini' },
              { value: 'bedrock', label: 'bedrock' },
            ]}
          />
        </Form.Item>
        <Form.Item name="base_url" label="Base URL" rules={[{ required: true }]}>
          <Input />
        </Form.Item>
        <Form.Item name="api_key" label={editing ? 'API Key（留空保留）' : 'API Key'} rules={[{ required: !editing }]}>
          <Input.Password />
        </Form.Item>
        <Form.Item name="group" label="分组">
          <Select
            options={[
              { value: 'official', label: 'official' },
              { value: 'relay', label: 'relay' },
              { value: 'backup', label: 'backup' },
            ]}
          />
        </Form.Item>
        <Form.Item name="capabilities" label="能力标签">
          <Select
            mode="tags"
            placeholder="chat, embeddings, images…"
            tokenSeparators={[',']}
          />
        </Form.Item>
        <Space size="large" wrap>
          <Form.Item name="weight" label="权重">
            <InputNumber min={0} />
          </Form.Item>
          <Form.Item name="priority" label="优先级">
            <InputNumber />
          </Form.Item>
          <Form.Item name="enabled" label="启用" valuePropName="checked">
            <Switch />
          </Form.Item>
        </Space>
        <Space>
          <Button type="primary" htmlType="submit" loading={busy}>
            {editing ? '更新渠道' : '创建渠道'}
          </Button>
          {editing ? <Button onClick={resetForm}>取消</Button> : null}
        </Space>
      </Form>

      <Table
        rowKey="id"
        loading={loading}
        dataSource={filtered}
        pagination={false}
        locale={{ emptyText: '尚无渠道' }}
        columns={[
          {
            title: '名称',
            render: (_: unknown, ch: Channel) => (
              <Space direction="vertical" size={0}>
                <Typography.Text strong>{ch.name}</Typography.Text>
                <Typography.Text code type="secondary">
                  {ch.id}
                </Typography.Text>
              </Space>
            ),
          },
          { title: '供应商', dataIndex: 'provider', render: (p: string) => <Tag color="blue">{p}</Tag> },
          {
            title: '分组',
            dataIndex: 'group',
            render: (g?: string) => (g ? <Tag>{g}</Tag> : '—'),
          },
          {
            title: '能力',
            dataIndex: 'capabilities',
            render: (caps?: string[]) =>
              caps?.length ? (
                <Space size={[4, 4]} wrap>
                  {caps.map((c) => (
                    <Tag key={c}>{c}</Tag>
                  ))}
                </Space>
              ) : (
                '—'
              ),
          },
          { title: 'Base URL', dataIndex: 'base_url', ellipsis: true },
          { title: '权重', dataIndex: 'weight' },
          { title: '优先级', dataIndex: 'priority' },
          {
            title: '状态',
            dataIndex: 'enabled',
            render: (on: boolean) => <Tag color={on ? 'success' : 'default'}>{on ? '启用' : '停用'}</Tag>,
          },
          {
            title: '操作',
            render: (_: unknown, ch: Channel) => (
              <Space>
                <Button type="link" onClick={() => startEdit(ch)}>
                  编辑
                </Button>
                <Button
                  type="link"
                  onClick={() =>
                    void api.patch(`/api/admin/channels/${ch.id}`, { enabled: !ch.enabled }).then(load)
                  }
                >
                  {ch.enabled ? '停用' : '启用'}
                </Button>
                <Button
                  type="link"
                  danger
                  onClick={() => {
                    Modal.confirm({
                      title: `删除渠道 ${ch.id}？`,
                      onOk: () =>
                        api
                          .delete(`/api/admin/channels/${ch.id}`)
                          .then(() => {
                            if (editing && form.getFieldValue('id') === ch.id) resetForm()
                            load()
                          })
                          .catch((err: Error) => message.error(err.message)),
                    })
                  }}
                >
                  删除
                </Button>
              </Space>
            ),
          },
        ]}
      />
    </Card>
  )
}

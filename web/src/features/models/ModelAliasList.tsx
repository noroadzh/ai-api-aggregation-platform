import { Button, Card, Form, Input, Modal, Space, Table, Tag, Typography, message } from 'antd'
import { useCallback, useEffect, useState } from 'react'
import { api } from '../../api/client'
import type { ModelAlias } from '../../types/api'

type FormValues = { alias: string; channel_ids: string; description?: string }

export function ModelAliasList() {
  const [models, setModels] = useState<ModelAlias[]>([])
  const [busy, setBusy] = useState(false)
  const [editing, setEditing] = useState(false)
  const [form] = Form.useForm<FormValues>()

  const load = useCallback(() => {
    api
      .get<ModelAlias[]>('/api/admin/model-aliases')
      .then(setModels)
      .catch((err: Error) => message.error(err.message))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  function resetForm() {
    form.setFieldsValue({ alias: '', channel_ids: '', description: '' })
    setEditing(false)
  }

  async function onFinish(values: FormValues) {
    setBusy(true)
    const channel_ids = values.channel_ids
      .split(/[,，\s]+/)
      .map((s) => s.trim())
      .filter(Boolean)
    const body = {
      alias: values.alias.trim(),
      channel_ids,
      description: (values.description || '').trim(),
    }
    try {
      if (editing) {
        await api.put(`/api/admin/model-aliases/${encodeURIComponent(body.alias)}`, body)
      } else {
        await api.post('/api/admin/model-aliases', body)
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
    <Card title="模型别名">
      <Typography.Paragraph type="secondary">对外 model 名到候选渠道的映射；变更后即时刷新路由。</Typography.Paragraph>
      <Form form={form} layout="vertical" onFinish={(v) => void onFinish(v)} style={{ maxWidth: 640, marginBottom: 24 }}>
        <Form.Item name="alias" label="别名" rules={[{ required: true }]}>
          <Input disabled={editing} />
        </Form.Item>
        <Form.Item name="channel_ids" label="渠道 ID（逗号分隔）" rules={[{ required: true }]}>
          <Input />
        </Form.Item>
        <Form.Item name="description" label="说明">
          <Input />
        </Form.Item>
        <Space>
          <Button type="primary" htmlType="submit" loading={busy}>
            {editing ? '更新别名' : '创建别名'}
          </Button>
          {editing ? <Button onClick={resetForm}>取消</Button> : null}
        </Space>
      </Form>
      <Table
        rowKey="id"
        dataSource={models}
        pagination={false}
        locale={{ emptyText: '尚无模型别名' }}
        columns={[
          { title: '别名', dataIndex: 'alias', render: (a: string) => <Typography.Text code>{a}</Typography.Text> },
          {
            title: '绑定渠道',
            dataIndex: 'channel_ids',
            render: (ids: string[]) => (
              <Space wrap>
                {ids.map((id) => (
                  <Tag key={id}>{id}</Tag>
                ))}
              </Space>
            ),
          },
          { title: '说明', dataIndex: 'description', render: (d?: string) => d || '—' },
          {
            title: '操作',
            render: (_: unknown, m: ModelAlias) => (
              <Space>
                <Button
                  type="link"
                  onClick={() => {
                    setEditing(true)
                    form.setFieldsValue({
                      alias: m.alias,
                      channel_ids: m.channel_ids.join(', '),
                      description: m.description || '',
                    })
                  }}
                >
                  编辑
                </Button>
                <Button
                  type="link"
                  danger
                  onClick={() => {
                    Modal.confirm({
                      title: `删除模型别名 ${m.alias}？`,
                      onOk: () =>
                        api
                          .delete(`/api/admin/model-aliases/${encodeURIComponent(m.alias)}`)
                          .then(() => {
                            if (editing && form.getFieldValue('alias') === m.alias) resetForm()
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

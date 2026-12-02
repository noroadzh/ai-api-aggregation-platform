import { Button, Card, Form, Input, InputNumber, Select, Space, Table, Typography, message } from 'antd'
import { useCallback, useEffect, useState } from 'react'
import { api } from '../../api/client'
import { useAuth } from '../auth/AuthContext'
import { canMutate } from '../auth/types'
import type { PriceBook, PriceItem } from '../../types/api'

export function PriceBookPanel() {
  const { session } = useAuth()
  const mutable = canMutate(session!.role)
  const [book, setBook] = useState<PriceBook | null>(null)
  const [loading, setLoading] = useState(false)
  const [busy, setBusy] = useState(false)
  const [form] = Form.useForm<PriceItem>()

  const load = useCallback(() => {
    setLoading(true)
    api
      .get<PriceBook[]>('/api/admin/price-books')
      .then((books) => setBook(books[0] ?? null))
      .catch((err: Error) => message.error(err.message))
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  async function onUpsert(values: PriceItem) {
    setBusy(true)
    try {
      const pb = await api.put<PriceBook>('/api/admin/price-books/items', {
        model_alias: values.model_alias.trim(),
        channel_id: values.channel_id?.trim() || '',
        currency: values.currency || 'USD',
        prompt_micro_per_1k: Number(values.prompt_micro_per_1k) || 0,
        completion_micro_per_1k: Number(values.completion_micro_per_1k) || 0,
        cost_prompt_micro_per_1k: Number(values.cost_prompt_micro_per_1k) || 0,
        cost_completion_micro_per_1k: Number(values.cost_completion_micro_per_1k) || 0,
      })
      setBook(pb)
      form.resetFields()
      message.success('已保存价目项')
    } catch (err) {
      message.error(err instanceof Error ? err.message : '保存失败')
    } finally {
      setBusy(false)
    }
  }

  async function onDelete(model: string, channelId?: string) {
    setBusy(true)
    try {
      const q = channelId ? `?channel_id=${encodeURIComponent(channelId)}` : ''
      const pb = await api.delete<PriceBook>(`/api/admin/price-books/items/${encodeURIComponent(model)}${q}`)
      setBook(pb)
      message.success('已删除')
    } catch (err) {
      message.error(err instanceof Error ? err.message : '删除失败')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card title="价目表" loading={loading}>
      <Typography.Paragraph type="secondary">
        {book ? `${book.id} / ${book.version}` : '尚无价目'}；售价与成本均为 micro / 1K tokens。
      </Typography.Paragraph>
      <Form
        form={form}
        layout="inline"
        initialValues={{ currency: 'USD' }}
        onFinish={(v) => void onUpsert(v)}
        style={{ marginBottom: 16, rowGap: 8 }}
        disabled={!mutable}
      >
        <Form.Item name="model_alias" rules={[{ required: true }]}>
          <Input placeholder="模型别名" />
        </Form.Item>
        <Form.Item name="channel_id">
          <Input placeholder="渠道 ID（可选）" />
        </Form.Item>
        <Form.Item name="currency">
          <Select
            style={{ width: 100 }}
            options={[
              { value: 'USD', label: 'USD' },
              { value: 'CNY', label: 'CNY' },
            ]}
          />
        </Form.Item>
        <Form.Item name="prompt_micro_per_1k" rules={[{ required: true }]}>
          <InputNumber placeholder="售价 prompt" />
        </Form.Item>
        <Form.Item name="completion_micro_per_1k" rules={[{ required: true }]}>
          <InputNumber placeholder="售价 completion" />
        </Form.Item>
        <Form.Item name="cost_prompt_micro_per_1k">
          <InputNumber placeholder="成本 prompt" />
        </Form.Item>
        <Form.Item name="cost_completion_micro_per_1k">
          <InputNumber placeholder="成本 completion" />
        </Form.Item>
        <Form.Item>
          <Button type="primary" htmlType="submit" loading={busy}>
            保存项
          </Button>
        </Form.Item>
      </Form>
      <Table
        rowKey={(r) => `${r.model_alias}::${r.channel_id || ''}`}
        dataSource={book?.items ?? []}
        pagination={false}
        locale={{ emptyText: '暂无价目项' }}
        columns={[
          { title: '模型', dataIndex: 'model_alias' },
          { title: '渠道', dataIndex: 'channel_id', render: (v: string) => v || '（全局）' },
          { title: '币种', dataIndex: 'currency' },
          { title: '售价 P/C', render: (_: unknown, r: PriceItem) => `${r.prompt_micro_per_1k} / ${r.completion_micro_per_1k}` },
          {
            title: '成本 P/C',
            render: (_: unknown, r: PriceItem) =>
              `${r.cost_prompt_micro_per_1k ?? 0} / ${r.cost_completion_micro_per_1k ?? 0}`,
          },
          {
            title: '操作',
            render: (_: unknown, r: PriceItem) => (
              <Space>
                <Button
                  type="link"
                  onClick={() =>
                    form.setFieldsValue({
                      model_alias: r.model_alias,
                      channel_id: r.channel_id || '',
                      currency: r.currency,
                      prompt_micro_per_1k: r.prompt_micro_per_1k,
                      completion_micro_per_1k: r.completion_micro_per_1k,
                      cost_prompt_micro_per_1k: r.cost_prompt_micro_per_1k,
                      cost_completion_micro_per_1k: r.cost_completion_micro_per_1k,
                    })
                  }
                >
                  编辑
                </Button>
                {mutable ? (
                  <Button type="link" danger onClick={() => void onDelete(r.model_alias, r.channel_id)}>
                    删除
                  </Button>
                ) : null}
              </Space>
            ),
          },
        ]}
      />
    </Card>
  )
}

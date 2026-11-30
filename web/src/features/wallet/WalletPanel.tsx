import { Button, Card, Form, Input, InputNumber, Table, Tag, Typography, message } from 'antd'
import { useCallback, useEffect, useState } from 'react'
import { api } from '../../api/client'

type RedeemCode = {
  code: string
  amount_micro: number
  currency: string
  note: string
  status: string
  redeemed_by?: string
  created_at: string
}

export function WalletPanel() {
  const [codes, setCodes] = useState<RedeemCode[]>([])
  const [busy, setBusy] = useState(false)
  const [form] = Form.useForm<{ amount: number; count: number; note?: string }>()

  const load = useCallback(() => {
    api
      .get<RedeemCode[]>('/api/admin/redeem-codes')
      .then(setCodes)
      .catch((err: Error) => message.error(err.message))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  async function onCreate(values: { amount: number; count: number; note?: string }) {
    setBusy(true)
    try {
      await api.post('/api/admin/redeem-codes', {
        amount_micro: Math.round(Number(values.amount || 0) * 1_000_000),
        count: Number(values.count || 1),
        note: values.note || '',
        currency: 'USD',
      })
      form.resetFields()
      message.success('已生成')
      load()
    } catch (err) {
      message.error(err instanceof Error ? err.message : '创建失败')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card title="钱包 / 充值码">
      <Typography.Paragraph type="secondary">生成充值码；用户在个人中心兑换。调账见用户管理。</Typography.Paragraph>
      <Form
        form={form}
        layout="inline"
        initialValues={{ amount: 10, count: 1 }}
        onFinish={(v) => void onCreate(v)}
        style={{ marginBottom: 24, rowGap: 12 }}
      >
        <Form.Item name="amount" label="面额（元）">
          <InputNumber min={0} step={0.01} />
        </Form.Item>
        <Form.Item name="count" label="数量">
          <InputNumber min={1} />
        </Form.Item>
        <Form.Item name="note" label="备注">
          <Input />
        </Form.Item>
        <Form.Item>
          <Button type="primary" htmlType="submit" loading={busy}>
            生成充值码
          </Button>
        </Form.Item>
      </Form>
      <Table
        rowKey="code"
        dataSource={codes}
        pagination={false}
        locale={{ emptyText: '暂无充值码' }}
        columns={[
          { title: '码', dataIndex: 'code', render: (c: string) => <Typography.Text code copyable>{c}</Typography.Text> },
          {
            title: '面额',
            render: (_: unknown, c: RedeemCode) => `${c.currency} ${(c.amount_micro / 1_000_000).toFixed(2)}`,
          },
          {
            title: '状态',
            dataIndex: 'status',
            render: (s: string) => <Tag color={s === 'unused' ? 'success' : 'default'}>{s}</Tag>,
          },
          { title: '兑换人', dataIndex: 'redeemed_by', render: (v?: string) => v || '—' },
        ]}
      />
    </Card>
  )
}

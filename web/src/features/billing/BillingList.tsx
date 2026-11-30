import { Button, Card, Space, Table, Tag, Typography, message } from 'antd'
import { useCallback, useEffect, useState } from 'react'
import { api } from '../../api/client'
import type { Invoice, UsageRow } from '../../types/api'

function formatMicro(amountMicro: number, currency: string): string {
  return `${currency} ${(amountMicro / 1_000_000).toFixed(2)}`
}

const statusMap: Record<string, { color: string; label: string }> = {
  draft: { color: 'default', label: '草稿' },
  issued: { color: 'processing', label: '已出账' },
  paid: { color: 'success', label: '已支付' },
}

export function BillingList() {
  const [invoices, setInvoices] = useState<Invoice[]>([])
  const [loading, setLoading] = useState(false)
  const [busy, setBusy] = useState(false)
  const [linesById, setLinesById] = useState<Record<string, UsageRow[]>>({})

  const load = useCallback(() => {
    setLoading(true)
    api
      .get<Invoice[]>('/api/tenant/invoices')
      .then(setInvoices)
      .catch((err: Error) => message.error(err.message))
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  async function rebuild() {
    setBusy(true)
    try {
      await api.post('/api/tenant/invoices/rebuild', {})
      message.success('已重建')
      load()
    } catch (err) {
      message.error(err instanceof Error ? err.message : '重建失败')
    } finally {
      setBusy(false)
    }
  }

  async function loadLines(id: string) {
    if (linesById[id]) return
    try {
      const rows = await api.get<UsageRow[]>(`/api/tenant/invoices/${id}/lines`)
      setLinesById((prev) => ({ ...prev, [id]: rows }))
    } catch (err) {
      message.error(err instanceof Error ? err.message : '加载明细失败')
    }
  }

  return (
    <Card
      title="账单"
      extra={
        <Space>
          <Button onClick={() => window.open('/api/tenant/exports/cost-by-project.csv', '_blank')}>按项目导出</Button>
          <Button type="primary" loading={busy} onClick={() => void rebuild()}>
            按本月用量重建
          </Button>
        </Space>
      }
    >
      <Typography.Paragraph type="secondary">按价目批价后的账期汇总；展开行查看用量明细。</Typography.Paragraph>
      <Table
        rowKey="id"
        loading={loading}
        dataSource={invoices}
        pagination={false}
        locale={{ emptyText: '暂无账单' }}
        expandable={{
          onExpand: (expanded, record) => {
            if (expanded) void loadLines(record.id)
          },
          expandedRowRender: (record) => {
            const rows = linesById[record.id]
            if (!rows) return <Typography.Text type="secondary">加载中…</Typography.Text>
            if (rows.length === 0) return <Typography.Text type="secondary">该账期无用量行</Typography.Text>
            return (
              <Table
                size="small"
                rowKey="request_id"
                pagination={false}
                dataSource={rows}
                columns={[
                  { title: 'Request', dataIndex: 'request_id', render: (id: string) => <Typography.Text code>{id}</Typography.Text> },
                  { title: '模型', dataIndex: 'model_alias' },
                  { title: '渠道', dataIndex: 'channel_id' },
                  {
                    title: 'Tokens',
                    render: (_: unknown, r: UsageRow) => `${r.prompt_tokens}/${r.completion_tokens}`,
                  },
                  { title: '状态', dataIndex: 'status' },
                ]}
              />
            )
          },
        }}
        columns={[
          { title: '账期', dataIndex: 'period' },
          { title: '账单号', dataIndex: 'id', render: (id: string) => <Typography.Text code>{id}</Typography.Text> },
          {
            title: '金额',
            render: (_: unknown, inv: Invoice) => formatMicro(inv.amount_micro, inv.currency),
          },
          {
            title: '状态',
            dataIndex: 'status',
            render: (s: string) => {
              const meta = statusMap[s] ?? { color: 'default', label: s }
              return <Tag color={meta.color}>{meta.label}</Tag>
            },
          },
        ]}
      />
    </Card>
  )
}

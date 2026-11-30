import { Button, Card, Col, Row, Statistic, Table, Tag, Typography, message } from 'antd'
import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import type { UsageSummary as UsageSummaryType } from '../../types/api'
import { useAuth } from '../auth/AuthContext'

function formatMicro(amountMicro: number, currency: string): string {
  return `${currency} ${(amountMicro / 1_000_000).toFixed(6)}`
}

export function UsageSummary() {
  const { session } = useAuth()
  const [summary, setSummary] = useState<UsageSummaryType | null>(null)
  const [loading, setLoading] = useState(false)
  const [exporting, setExporting] = useState(false)

  useEffect(() => {
    const path = session?.role === 'admin' ? '/api/admin/usage' : '/api/tenant/usage'
    setLoading(true)
    api
      .get<UsageSummaryType>(path)
      .then(setSummary)
      .catch((err: Error) => message.error(err.message))
      .finally(() => setLoading(false))
  }, [session?.role])

  async function onExport() {
    setExporting(true)
    try {
      const path =
        session?.role === 'admin' ? '/api/admin/exports/usage.csv' : '/api/tenant/exports/usage.csv'
      await api.download(path, 'usage-export.csv')
    } catch (err) {
      message.error(err instanceof Error ? err.message : '导出失败')
    } finally {
      setExporting(false)
    }
  }

  const rows = summary?.rows ?? []

  return (
    <Card
      title="用量"
      loading={loading}
      extra={
        <Button loading={exporting} onClick={() => void onExport()}>
          导出 CSV
        </Button>
      }
    >
      <Typography.Paragraph type="secondary">计量明细；可导出 CSV 用于对账。</Typography.Paragraph>
      {summary ? (
        <Row gutter={16} style={{ marginBottom: 24 }}>
          <Col span={6}>
            <Statistic title="请求数" value={summary.request_count} />
          </Col>
          <Col span={6}>
            <Statistic title="Prompt tokens" value={summary.prompt_tokens} />
          </Col>
          <Col span={6}>
            <Statistic title="Completion tokens" value={summary.completion_tokens} />
          </Col>
          <Col span={6}>
            <Statistic title="计费金额" value={formatMicro(summary.amount_micro, summary.currency)} />
          </Col>
        </Row>
      ) : null}
      <Table
        rowKey="request_id"
        dataSource={rows}
        pagination={{ pageSize: 20 }}
        locale={{ emptyText: '暂无用量明细' }}
        columns={[
          {
            title: 'Request ID',
            dataIndex: 'request_id',
            render: (id: string) => <Typography.Text code>{id}</Typography.Text>,
          },
          { title: '模型', dataIndex: 'model_alias' },
          {
            title: '渠道',
            dataIndex: 'channel_id',
            render: (id: string) => <Typography.Text code>{id}</Typography.Text>,
          },
          {
            title: 'Tokens',
            render: (_: unknown, row: { prompt_tokens: number; completion_tokens: number }) =>
              `${row.prompt_tokens} / ${row.completion_tokens}`,
          },
          {
            title: '状态',
            dataIndex: 'status',
            render: (s: string) => <Tag color={s === 'success' ? 'success' : 'error'}>{s}</Tag>,
          },
        ]}
      />
    </Card>
  )
}
import { Button, Card, Col, DatePicker, Row, Space, Statistic, Table, Tag, Typography, message } from 'antd'
import type { Dayjs } from 'dayjs'
import { useCallback, useEffect, useState } from 'react'
import { api } from '../../api/client'
import { DATE_FMT, formatDate } from '../../lib/date'
import type { UsageRow, UsageSummary as UsageSummaryType } from '../../types/api'
import { useAuth } from '../auth/AuthContext'

const { RangePicker } = DatePicker

function formatMicro(amountMicro: number, currency: string): string {
  return `${currency} ${(amountMicro / 1_000_000).toFixed(6)}`
}

export function UsageSummary() {
  const { session } = useAuth()
  const [summary, setSummary] = useState<UsageSummaryType | null>(null)
  const [loading, setLoading] = useState(false)
  const [exporting, setExporting] = useState(false)
  const [range, setRange] = useState<[Dayjs | null, Dayjs | null] | null>(null)

  const load = useCallback(() => {
    const path = session && (session.role === 'admin' || session.role === 'operator' || session.role === 'readonly')
      ? '/api/admin/usage'
      : '/api/tenant/usage'
    const params = new URLSearchParams()
    if (range?.[0]) params.set('from', range[0].format(DATE_FMT))
    if (range?.[1]) params.set('to', range[1].format(DATE_FMT))
    const q = params.toString()
    setLoading(true)
    api
      .get<UsageSummaryType>(q ? `${path}?${q}` : path)
      .then(setSummary)
      .catch((err: Error) => message.error(err.message))
      .finally(() => setLoading(false))
  }, [session?.role, range])

  useEffect(() => {
    load()
  }, [load])

  async function onExport() {
    setExporting(true)
    try {
      const staff =
        session?.role === 'admin' || session?.role === 'operator' || session?.role === 'readonly'
      const path = staff ? '/api/admin/exports/usage.csv' : '/api/tenant/exports/usage.csv'
      await api.download(path, 'usage-export.csv')
    } catch (err) {
      message.error(err instanceof Error ? err.message : '导出失败')
    } finally {
      setExporting(false)
    }
  }

  async function onExportSettlement() {
    setExporting(true)
    try {
      await api.download('/api/admin/exports/settlement.csv', 'settlement-by-channel.csv')
    } catch (err) {
      message.error(err instanceof Error ? err.message : '结算导出失败')
    } finally {
      setExporting(false)
    }
  }

  async function onExportDeptCost() {
    setExporting(true)
    try {
      const staff =
        session?.role === 'admin' || session?.role === 'operator' || session?.role === 'readonly'
      const path = staff
        ? '/api/admin/exports/cost-by-department.csv'
        : '/api/tenant/exports/cost-by-department.csv'
      await api.download(path, 'cost-by-department.csv')
    } catch (err) {
      message.error(err instanceof Error ? err.message : '部门成本导出失败')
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
        <Space>
          <RangePicker
            format={DATE_FMT}
            value={range}
            onChange={(v) => setRange(v)}
            allowClear
          />
          <Button loading={exporting} onClick={() => void onExport()}>
            导出 CSV
          </Button>
          {session?.role === 'admin' || session?.role === 'operator' || session?.role === 'readonly' ? (
            <Button loading={exporting} onClick={() => void onExportSettlement()}>
              结算 CSV
            </Button>
          ) : null}
          <Button loading={exporting} onClick={() => void onExportDeptCost()}>
            部门成本
          </Button>
        </Space>
      }
    >
      <Typography.Paragraph type="secondary">计量明细；可按日期筛选并导出 CSV 对账。</Typography.Paragraph>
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
            render: (_: unknown, row: UsageRow) => `${row.prompt_tokens} / ${row.completion_tokens}`,
          },
          {
            title: '耗时(ms)',
            dataIndex: 'latency_ms',
            render: (ms?: number) => (ms && ms > 0 ? ms : '—'),
          },
          {
            title: '时间',
            dataIndex: 'created_at',
            render: (v?: string) => formatDate(v),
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

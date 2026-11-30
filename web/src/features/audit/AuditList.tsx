import { Card, Table, Typography, message } from 'antd'
import dayjs from 'dayjs'
import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import type { AuditEntry } from '../../types/api'

export function AuditList() {
  const [rows, setRows] = useState<AuditEntry[]>([])
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    setLoading(true)
    api
      .get<AuditEntry[]>('/api/admin/audit-logs')
      .then(setRows)
      .catch((err: Error) => message.error(err.message))
      .finally(() => setLoading(false))
  }, [])

  return (
    <Card title="审计">
      <Typography.Paragraph type="secondary">控制台登录与写操作记录（不含密钥明文）。</Typography.Paragraph>
      <Table
        rowKey="id"
        loading={loading}
        dataSource={rows}
        pagination={{ pageSize: 20 }}
        locale={{ emptyText: '暂无审计' }}
        columns={[
          {
            title: '时间',
            dataIndex: 'created_at',
            render: (t: string) => (t ? dayjs(t).format('YYYY-MM-DD HH:mm:ss') : '—'),
          },
          { title: '操作者', dataIndex: 'actor' },
          { title: '动作', dataIndex: 'action', render: (a: string) => <Typography.Text code>{a}</Typography.Text> },
          { title: '对象', dataIndex: 'target', render: (t: string) => <Typography.Text code>{t}</Typography.Text> },
          {
            title: '摘要',
            dataIndex: 'payload_digest',
            render: (d?: string) => <Typography.Text type="secondary">{d || '—'}</Typography.Text>,
          },
        ]}
      />
    </Card>
  )
}

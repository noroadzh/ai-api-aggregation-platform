import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import { PageCard } from '../../components/ui/PageCard'
import { useAuth } from '../auth/AuthContext'
import type { UsageSummary as UsageSummaryType } from '../../types/api'
import styles from './UsageSummary.module.css'

function formatMicro(amountMicro: number, currency: string): string {
  return `${currency} ${(amountMicro / 1_000_000).toFixed(6)}`
}

export function UsageSummary() {
  const { session } = useAuth()
  const [summary, setSummary] = useState<UsageSummaryType | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [exporting, setExporting] = useState(false)

  useEffect(() => {
    const path = session?.role === 'operator' ? '/api/admin/usage' : '/api/tenant/usage'
    api
      .get<UsageSummaryType>(path)
      .then(setSummary)
      .catch((err: Error) => setError(err.message))
  }, [session?.role])

  async function onExport() {
    setExporting(true)
    setError(null)
    try {
      const path =
        session?.role === 'operator' ? '/api/admin/exports/usage.csv' : '/api/tenant/exports/usage.csv'
      await api.download(path, 'usage-export.csv')
    } catch (err) {
      setError(err instanceof Error ? err.message : '导出失败')
    } finally {
      setExporting(false)
    }
  }

  const rows = summary?.rows ?? []

  return (
    <PageCard
      title="用量"
      description="计量明细；可导出 CSV 用于对账。"
      actions={
        <Button disabled={exporting} onClick={() => void onExport()}>
          {exporting ? '导出中…' : '导出 CSV'}
        </Button>
      }
    >
      {error ? <p className={styles.hint}>{error}</p> : null}
      {summary ? (
        <div className={styles.grid}>
          <div>
            <span>请求数</span>
            <strong>{summary.request_count.toLocaleString()}</strong>
          </div>
          <div>
            <span>Prompt tokens</span>
            <strong>{summary.prompt_tokens.toLocaleString()}</strong>
          </div>
          <div>
            <span>Completion tokens</span>
            <strong>{summary.completion_tokens.toLocaleString()}</strong>
          </div>
          <div>
            <span>计费金额</span>
            <strong>{formatMicro(summary.amount_micro, summary.currency)}</strong>
          </div>
        </div>
      ) : null}

      {!error && summary && rows.length === 0 ? (
        <EmptyState title="暂无用量明细">发起 Chat 后将出现 request 级记录。</EmptyState>
      ) : null}
      {rows.length > 0 ? (
        <table className={styles.table}>
          <thead>
            <tr>
              <th>Request ID</th>
              <th>模型</th>
              <th>渠道</th>
              <th>Tokens</th>
              <th>状态</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((row) => (
              <tr key={row.request_id}>
                <td className={styles.mono}>{row.request_id}</td>
                <td>{row.model_alias}</td>
                <td className={styles.mono}>{row.channel_id}</td>
                <td>
                  {row.prompt_tokens} / {row.completion_tokens}
                </td>
                <td>
                  <Badge tone={row.status === 'ok' || row.status === 'success' ? 'success' : 'danger'}>
                    {row.status}
                  </Badge>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : null}
    </PageCard>
  )
}

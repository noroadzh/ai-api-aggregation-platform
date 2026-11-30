import { Badge } from '../../components/ui/Badge'
import { EmptyState } from '../../components/ui/EmptyState'
import { PageCard } from '../../components/ui/PageCard'
import { mockUsageRows, mockUsageSummary } from '../../mocks/data'
import styles from './UsageSummary.module.css'

function formatMicro(amountMicro: number, currency: string): string {
  return `${currency} ${(amountMicro / 1_000_000).toFixed(6)}`
}

export function UsageSummary() {
  const summary = mockUsageSummary
  const rows = mockUsageRows

  return (
    <PageCard title="用量" description="汇总与明细来自 mock；接控制面后按租户/时间筛选。">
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

      {rows.length === 0 ? (
        <EmptyState title="暂无用量明细">发起 Chat 请求后将在此展示。</EmptyState>
      ) : (
        <table className={styles.table}>
          <thead>
            <tr>
              <th>时间</th>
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
                <td>{new Date(row.created_at).toLocaleString()}</td>
                <td className={styles.mono}>{row.request_id}</td>
                <td>{row.model_alias}</td>
                <td className={styles.mono}>{row.channel_id}</td>
                <td>
                  {row.prompt_tokens} / {row.completion_tokens}
                </td>
                <td>
                  <Badge tone={row.status === 'ok' ? 'success' : 'danger'}>{row.status}</Badge>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </PageCard>
  )
}

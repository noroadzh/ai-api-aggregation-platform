import { useCallback, useEffect, useState } from 'react'
import { api } from '../../api/client'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import { PageCard } from '../../components/ui/PageCard'
import type { Invoice } from '../../types/api'
import styles from './BillingList.module.css'

function formatMicro(amountMicro: number, currency: string): string {
  return `${currency} ${(amountMicro / 1_000_000).toFixed(2)}`
}

const statusLabel: Record<string, string> = {
  draft: '草稿',
  issued: '已出账',
  paid: '已支付',
}

export function BillingList() {
  const [invoices, setInvoices] = useState<Invoice[]>([])
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  const load = useCallback(() => {
    api
      .get<Invoice[]>('/api/tenant/invoices')
      .then(setInvoices)
      .catch((err: Error) => setError(err.message))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  async function rebuild() {
    setBusy(true)
    setError(null)
    try {
      await api.post('/api/tenant/invoices/rebuild', {})
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : '重建失败')
    } finally {
      setBusy(false)
    }
  }

  return (
    <PageCard
      title="账单"
      description="按价目批价后的账期汇总。可导出按项目成本分摊 CSV。"
      actions={
        <>
          <Button
            variant="ghost"
            onClick={() => {
              window.open('/api/tenant/exports/cost-by-project.csv', '_blank')
            }}
          >
            按项目导出
          </Button>
          <Button disabled={busy} onClick={() => void rebuild()}>
            {busy ? '重建中…' : '按本月用量重建'}
          </Button>
        </>
      }
    >
      {error ? <p className={styles.hint}>{error}</p> : null}
      {!error && invoices.length === 0 ? <EmptyState title="暂无账单">账期结束后将生成汇总。</EmptyState> : null}
      {invoices.length > 0 ? (
        <table className={styles.table}>
          <thead>
            <tr>
              <th>账期</th>
              <th>账单号</th>
              <th>金额</th>
              <th>状态</th>
            </tr>
          </thead>
          <tbody>
            {invoices.map((inv) => (
              <tr key={inv.id}>
                <td>{inv.period}</td>
                <td className={styles.mono}>{inv.id}</td>
                <td>{formatMicro(inv.amount_micro, inv.currency)}</td>
                <td>
                  <Badge tone={inv.status === 'paid' ? 'success' : inv.status === 'issued' ? 'accent' : 'neutral'}>
                    {statusLabel[inv.status] ?? inv.status}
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

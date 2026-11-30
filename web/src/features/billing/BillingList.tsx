import { Badge } from '../../components/ui/Badge'
import { EmptyState } from '../../components/ui/EmptyState'
import { PageCard } from '../../components/ui/PageCard'
import { mockInvoices } from '../../mocks/data'
import styles from './BillingList.module.css'

function formatMicro(amountMicro: number, currency: string): string {
  return `${currency} ${(amountMicro / 1_000_000).toFixed(2)}`
}

const statusLabel = {
  draft: '草稿',
  issued: '已出账',
  paid: '已支付',
} as const

export function BillingList() {
  return (
    <PageCard title="账单" description="周期账单（mock）。金额由 micro 换算展示；币种遵循租户记账币种。">
      {mockInvoices.length === 0 ? (
        <EmptyState title="暂无账单">账期结束后将生成汇总账单。</EmptyState>
      ) : (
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
            {mockInvoices.map((inv) => (
              <tr key={inv.id}>
                <td>{inv.period}</td>
                <td className={styles.mono}>{inv.id}</td>
                <td>{formatMicro(inv.amount_micro, inv.currency)}</td>
                <td>
                  <Badge tone={inv.status === 'paid' ? 'success' : inv.status === 'issued' ? 'accent' : 'neutral'}>
                    {statusLabel[inv.status]}
                  </Badge>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </PageCard>
  )
}

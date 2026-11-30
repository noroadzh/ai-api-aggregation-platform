import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import { PageCard } from '../../components/ui/PageCard'
import type { UsageSummary as UsageSummaryType } from '../../types/api'
import styles from './UsageSummary.module.css'

function formatMicro(amountMicro: number, currency: string): string {
  const major = amountMicro / 1_000_000
  return `${currency} ${major.toFixed(6)}`
}

export function UsageSummary() {
  const [summary, setSummary] = useState<UsageSummaryType | null>(null)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false
    api
      .get<UsageSummaryType>('/api/tenant/usage')
      .then((data) => {
        if (!cancelled) {
          setSummary(data)
          setError(null)
        }
      })
      .catch((err: Error) => {
        if (!cancelled) {
          setSummary(null)
          setError(err.message)
        }
      })
    return () => {
      cancelled = true
    }
  }, [])

  return (
    <PageCard title="用量" description="按请求与 token 汇总；金额以 micro 单位换算展示（USD / CNY）。">
      {error && !summary ? (
        <p className={styles.hint}>暂无用量数据（{error}）</p>
      ) : null}
      {summary ? (
        <div className={styles.grid}>
          <div>
            <span>请求数</span>
            <strong>{summary.request_count}</strong>
          </div>
          <div>
            <span>Prompt tokens</span>
            <strong>{summary.prompt_tokens}</strong>
          </div>
          <div>
            <span>Completion tokens</span>
            <strong>{summary.completion_tokens}</strong>
          </div>
          <div>
            <span>计费金额</span>
            <strong>{formatMicro(summary.amount_micro, summary.currency)}</strong>
          </div>
        </div>
      ) : null}
      {!summary && !error ? <p className={styles.hint}>加载中…</p> : null}
    </PageCard>
  )
}

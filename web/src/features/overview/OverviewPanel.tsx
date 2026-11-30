import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import { PageCard } from '../../components/ui/PageCard'
import { Badge } from '../../components/ui/Badge'
import { useAuth } from '../auth/AuthContext'
import { mockChannels, mockKeys, mockUsageSummary } from '../../mocks/data'
import styles from './OverviewPanel.module.css'

function formatMicro(amountMicro: number, currency: string): string {
  return `${currency} ${(amountMicro / 1_000_000).toFixed(2)}`
}

export function OverviewPanel() {
  const { session } = useAuth()
  const role = session!.role
  const [health, setHealth] = useState<string | null>(null)
  const [healthError, setHealthError] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false
    api
      .healthz()
      .then((text) => {
        if (!cancelled) {
          setHealth(text.trim() || 'ok')
          setHealthError(null)
        }
      })
      .catch((err: Error) => {
        if (!cancelled) {
          setHealthError(err.message)
          setHealth(null)
        }
      })
    return () => {
      cancelled = true
    }
  }, [])

  const enabledChannels = mockChannels.filter((c) => c.enabled).length
  const activeKeys = mockKeys.filter((k) => k.status === 'active').length

  return (
    <PageCard
      title="总览"
      description={
        role === 'operator'
          ? '运营视角：网关健康与渠道可用性（部分指标为 mock）。'
          : '租户视角：用量与凭证概况（部分指标为 mock）。'
      }
    >
      <div className={styles.grid}>
        <div className={styles.metric}>
          <span>网关健康</span>
          <strong>{healthError ? '不可用' : (health ?? '检查中…')}</strong>
          {healthError ? (
            <p className={styles.hint}>
              未连上 Gateway（{healthError}）。可本地启动 `server` 后刷新。
            </p>
          ) : (
            <Badge tone="success">/healthz</Badge>
          )}
        </div>
        {role === 'operator' ? (
          <div className={styles.metric}>
            <span>启用渠道</span>
            <strong>
              {enabledChannels} / {mockChannels.length}
            </strong>
            <Badge tone="accent">mock</Badge>
          </div>
        ) : (
          <div className={styles.metric}>
            <span>有效 API Key</span>
            <strong>{activeKeys}</strong>
            <Badge tone="accent">mock</Badge>
          </div>
        )}
        <div className={styles.metric}>
          <span>本月请求</span>
          <strong>{mockUsageSummary.request_count.toLocaleString()}</strong>
          <Badge tone="accent">mock</Badge>
        </div>
        <div className={styles.metric}>
          <span>{role === 'tenant' ? '本月预估费用' : '计量金额（演示）'}</span>
          <strong>{formatMicro(mockUsageSummary.amount_micro, mockUsageSummary.currency)}</strong>
          <Badge tone="accent">mock</Badge>
        </div>
      </div>
    </PageCard>
  )
}

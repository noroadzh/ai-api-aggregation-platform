import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import { Badge } from '../../components/ui/Badge'
import { PageCard } from '../../components/ui/PageCard'
import { useAuth } from '../auth/AuthContext'
import type { Channel, UsageSummary } from '../../types/api'
import styles from './OverviewPanel.module.css'

export function OverviewPanel() {
  const { session } = useAuth()
  const role = session!.role
  const [health, setHealth] = useState<string | null>(null)
  const [healthError, setHealthError] = useState<string | null>(null)
  const [channelCount, setChannelCount] = useState<string>('—')
  const [usageCount, setUsageCount] = useState<string>('—')
  const [balanceLabel, setBalanceLabel] = useState<string>('—')
  const [deployMode, setDeployMode] = useState<string>('—')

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

    if (role === 'operator') {
      api
        .get<Channel[]>('/api/admin/channels')
        .then((chs) => {
          if (!cancelled) {
            const enabled = chs.filter((c) => c.enabled).length
            setChannelCount(`${enabled} / ${chs.length}`)
          }
        })
        .catch(() => undefined)
      api
        .get<UsageSummary>('/api/admin/usage')
        .then((u) => {
          if (!cancelled) setUsageCount(String(u.request_count))
        })
        .catch(() => undefined)
      api
        .get<{ mode: string; isolation_strict: boolean }>('/api/admin/deployment')
        .then((d) => {
          if (!cancelled) {
            setDeployMode(d.isolation_strict ? `${d.mode} · 硬隔离` : d.mode)
          }
        })
        .catch(() => undefined)
    } else {
      api
        .get<UsageSummary>('/api/tenant/usage')
        .then((u) => {
          if (!cancelled) setUsageCount(String(u.request_count))
        })
        .catch(() => undefined)
      api
        .get<{ balance_micro: number | null; currency: string; unlimited: boolean }>('/api/tenant/balance')
        .then((b) => {
          if (cancelled) return
          if (b.unlimited) {
            setBalanceLabel('不限')
            return
          }
          setBalanceLabel(`${b.currency} ${((b.balance_micro ?? 0) / 1_000_000).toFixed(2)}`)
        })
        .catch(() => undefined)
    }

    return () => {
      cancelled = true
    }
  }, [role])

  return (
    <PageCard
      title="总览"
      description={role === 'operator' ? '运营视角：健康与渠道。' : '租户视角：用量概况。'}
    >
      <div className={styles.grid}>
        <div className={styles.metric}>
          <span>网关健康</span>
          <strong>{healthError ? '不可用' : (health ?? '检查中…')}</strong>
          {healthError ? <p className={styles.hint}>{healthError}</p> : <Badge tone="success">/healthz</Badge>}
        </div>
        {role === 'operator' ? (
          <>
            <div className={styles.metric}>
              <span>部署形态</span>
              <strong>{deployMode}</strong>
            </div>
            <div className={styles.metric}>
              <span>启用渠道</span>
              <strong>{channelCount}</strong>
            </div>
          </>
        ) : (
          <div className={styles.metric}>
            <span>余额</span>
            <strong>{balanceLabel}</strong>
          </div>
        )}
        <div className={styles.metric}>
          <span>计量请求数</span>
          <strong>{usageCount}</strong>
        </div>
        <div className={styles.metric}>
          <span>登录用户</span>
          <strong>{session!.username}</strong>
          <Badge tone="accent">{session!.role}</Badge>
        </div>
      </div>
    </PageCard>
  )
}

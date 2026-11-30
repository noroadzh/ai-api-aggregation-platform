import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import { PageCard } from '../../components/ui/PageCard'
import styles from './OverviewPanel.module.css'

export function OverviewPanel() {
  const [status, setStatus] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false
    api
      .healthz()
      .then((text) => {
        if (!cancelled) {
          setStatus(text.trim() || 'ok')
          setError(null)
        }
      })
      .catch((err: Error) => {
        if (!cancelled) {
          setError(err.message)
        }
      })
    return () => {
      cancelled = true
    }
  }, [])

  return (
    <PageCard title="总览" description="控制台入口：检查网关健康状态与后续管理模块入口。">
      <div className={styles.grid}>
        <div className={styles.metric}>
          <span>网关健康</span>
          <strong>{error ? '不可用' : (status ?? '检查中…')}</strong>
          {error ? <p className={styles.error}>{error}</p> : null}
        </div>
        <div className={styles.metric}>
          <span>部署形态</span>
          <strong>SaaS / 私有化双形态</strong>
        </div>
        <div className={styles.metric}>
          <span>MVP 上游</span>
          <strong>OpenAI · Anthropic</strong>
        </div>
      </div>
    </PageCard>
  )
}

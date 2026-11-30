import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import { Button } from '../../components/ui/Button'
import { PageCard } from '../../components/ui/PageCard'
import type { ApiKey } from '../../types/api'
import styles from './ApiKeyList.module.css'

const emptyHint = '尚无 API Key。创建后仅展示前缀，明文仅创建时一次性返回。'

export function ApiKeyList() {
  const [keys, setKeys] = useState<ApiKey[]>([])
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    api
      .get<ApiKey[]>('/api/tenant/keys')
      .then((data) => {
        if (!cancelled) {
          setKeys(data)
          setError(null)
        }
      })
      .catch((err: Error) => {
        if (!cancelled) {
          setKeys([])
          setError(err.message)
        }
      })
      .finally(() => {
        if (!cancelled) {
          setLoading(false)
        }
      })
    return () => {
      cancelled = true
    }
  }, [])

  return (
    <PageCard
      title="API Keys"
      description="租户侧调用凭证；列表仅显示前缀与状态。"
      actions={<Button>创建 Key</Button>}
    >
      {loading ? <p className={styles.hint}>加载中…</p> : null}
      {!loading && keys.length === 0 ? (
        <p className={styles.hint}>{error ? `${emptyHint}（${error}）` : emptyHint}</p>
      ) : null}
      {keys.length > 0 ? (
        <ul className={styles.list}>
          {keys.map((key) => (
            <li key={key.id} className={styles.item}>
              <div>
                <strong>{key.name}</strong>
                <p className={styles.mono}>{key.prefix}…</p>
              </div>
              <span className={key.status === 'active' ? styles.active : styles.revoked}>
                {key.status === 'active' ? '有效' : '已吊销'}
              </span>
            </li>
          ))}
        </ul>
      ) : null}
    </PageCard>
  )
}

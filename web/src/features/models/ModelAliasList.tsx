import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import { Badge } from '../../components/ui/Badge'
import { EmptyState } from '../../components/ui/EmptyState'
import { PageCard } from '../../components/ui/PageCard'
import type { ModelAlias } from '../../types/api'
import styles from './ModelAliasList.module.css'

export function ModelAliasList() {
  const [models, setModels] = useState<ModelAlias[]>([])
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    api
      .get<ModelAlias[]>('/api/admin/model-aliases')
      .then(setModels)
      .catch((err: Error) => setError(err.message))
  }, [])

  return (
    <PageCard title="模型别名" description="对外 model 名到候选渠道的映射。">
      {error ? <p className={styles.hint}>{error}</p> : null}
      {!error && models.length === 0 ? <EmptyState title="尚无模型别名">在配置中声明 model_aliases。</EmptyState> : null}
      {models.length > 0 ? (
        <table className={styles.table}>
          <thead>
            <tr>
              <th>别名</th>
              <th>绑定渠道</th>
              <th>说明</th>
            </tr>
          </thead>
          <tbody>
            {models.map((m) => (
              <tr key={m.id}>
                <td className={styles.mono}>{m.alias}</td>
                <td className={styles.chips}>
                  {m.channel_ids.map((id) => (
                    <Badge key={id} tone="neutral">
                      {id}
                    </Badge>
                  ))}
                </td>
                <td>{m.description || '—'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : null}
    </PageCard>
  )
}

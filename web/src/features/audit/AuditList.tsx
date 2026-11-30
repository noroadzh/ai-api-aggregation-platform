import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import { EmptyState } from '../../components/ui/EmptyState'
import { PageCard } from '../../components/ui/PageCard'
import type { AuditEntry } from '../../types/api'
import styles from './AuditList.module.css'

export function AuditList() {
  const [rows, setRows] = useState<AuditEntry[]>([])
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    api
      .get<AuditEntry[]>('/api/admin/audit-logs')
      .then(setRows)
      .catch((err: Error) => setError(err.message))
  }, [])

  return (
    <PageCard title="审计" description="控制台登录与写操作记录（不含密钥明文）。">
      {error ? <p className={styles.hint}>{error}</p> : null}
      {!error && rows.length === 0 ? <EmptyState title="暂无审计">完成登录或变更后会出现记录。</EmptyState> : null}
      {rows.length > 0 ? (
        <table className={styles.table}>
          <thead>
            <tr>
              <th>时间</th>
              <th>操作者</th>
              <th>动作</th>
              <th>对象</th>
              <th>摘要</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((row) => (
              <tr key={row.id}>
                <td className={styles.mono}>{row.created_at}</td>
                <td>{row.actor}</td>
                <td className={styles.mono}>{row.action}</td>
                <td className={styles.mono}>{row.target}</td>
                <td className={styles.mono}>{row.payload_digest || '—'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : null}
    </PageCard>
  )
}

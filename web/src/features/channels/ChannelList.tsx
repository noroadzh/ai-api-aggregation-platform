import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import { Button } from '../../components/ui/Button'
import { PageCard } from '../../components/ui/PageCard'
import type { Channel } from '../../types/api'
import styles from './ChannelList.module.css'

const emptyHint = '尚无渠道数据。接入网关管理 API 后将在此列出 OpenAI / Anthropic 渠道。'

export function ChannelList() {
  const [channels, setChannels] = useState<Channel[]>([])
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    api
      .get<Channel[]>('/api/admin/channels')
      .then((data) => {
        if (!cancelled) {
          setChannels(data)
          setError(null)
        }
      })
      .catch((err: Error) => {
        if (!cancelled) {
          setChannels([])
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
      title="渠道"
      description="管理上游供应商渠道（OpenAI / Anthropic），密钥不回显明文。"
      actions={<Button variant="ghost">新建渠道</Button>}
    >
      {loading ? <p className={styles.hint}>加载中…</p> : null}
      {!loading && channels.length === 0 ? (
        <p className={styles.hint}>{error ? `${emptyHint}（${error}）` : emptyHint}</p>
      ) : null}
      {channels.length > 0 ? (
        <table className={styles.table}>
          <thead>
            <tr>
              <th>名称</th>
              <th>供应商</th>
              <th>Base URL</th>
              <th>状态</th>
            </tr>
          </thead>
          <tbody>
            {channels.map((ch) => (
              <tr key={ch.id}>
                <td>{ch.name}</td>
                <td>{ch.provider}</td>
                <td className={styles.mono}>{ch.base_url}</td>
                <td>{ch.enabled ? '启用' : '停用'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : null}
    </PageCard>
  )
}

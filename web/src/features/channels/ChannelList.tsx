import { useCallback, useEffect, useState } from 'react'
import { api } from '../../api/client'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import { PageCard } from '../../components/ui/PageCard'
import type { Channel } from '../../types/api'
import styles from './ChannelList.module.css'

export function ChannelList() {
  const [channels, setChannels] = useState<Channel[]>([])
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)

  const load = useCallback(() => {
    setLoading(true)
    api
      .get<Channel[]>('/api/admin/channels')
      .then((data) => {
        setChannels(data)
        setError(null)
      })
      .catch((err: Error) => setError(err.message))
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  async function onToggle(ch: Channel) {
    await api.patch(`/api/admin/channels/${ch.id}`, { enabled: !ch.enabled })
    load()
  }

  return (
    <PageCard title="渠道" description="上游渠道；密钥不回显。启停即时影响数据面路由。">
      {loading ? <p className={styles.hint}>加载中…</p> : null}
      {error ? <p className={styles.hint}>{error}</p> : null}
      {!loading && !error && channels.length === 0 ? (
        <EmptyState title="尚无渠道">配置 YAML 或后续创建接口写入渠道。</EmptyState>
      ) : null}
      {channels.length > 0 ? (
        <table className={styles.table}>
          <thead>
            <tr>
              <th>名称</th>
              <th>供应商</th>
              <th>Base URL</th>
              <th>权重</th>
              <th>优先级</th>
              <th>状态</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {channels.map((ch) => (
              <tr key={ch.id}>
                <td>{ch.name}</td>
                <td>
                  <Badge tone="accent">{ch.provider}</Badge>
                </td>
                <td className={styles.mono}>{ch.base_url}</td>
                <td>{ch.weight}</td>
                <td>{ch.priority}</td>
                <td>
                  <Badge tone={ch.enabled ? 'success' : 'neutral'}>{ch.enabled ? '启用' : '停用'}</Badge>
                </td>
                <td>
                  <Button variant="ghost" onClick={() => void onToggle(ch)}>
                    {ch.enabled ? '停用' : '启用'}
                  </Button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : null}
    </PageCard>
  )
}

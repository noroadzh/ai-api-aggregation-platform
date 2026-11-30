import { useState } from 'react'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import { PageCard } from '../../components/ui/PageCard'
import { mockChannels, toggleMockChannel } from '../../mocks/data'
import type { Channel } from '../../types/api'
import styles from './ChannelList.module.css'

export function ChannelList() {
  const [channels, setChannels] = useState<Channel[]>(() => [...mockChannels])

  function onToggle(id: string) {
    toggleMockChannel(id)
    setChannels([...mockChannels])
  }

  return (
    <PageCard
      title="渠道"
      description="上游渠道配置。密钥不回显；启停仅作用于本地 mock。"
      actions={<Button variant="ghost">新建渠道</Button>}
    >
      {channels.length === 0 ? (
        <EmptyState title="尚无渠道">接入控制面后将在此管理 OpenAI / Anthropic 渠道。</EmptyState>
      ) : (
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
                  <Button variant="ghost" onClick={() => onToggle(ch.id)}>
                    {ch.enabled ? '停用' : '启用'}
                  </Button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </PageCard>
  )
}

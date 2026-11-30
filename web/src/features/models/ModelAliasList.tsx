import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import { PageCard } from '../../components/ui/PageCard'
import { mockModels } from '../../mocks/data'
import styles from './ModelAliasList.module.css'

export function ModelAliasList() {
  return (
    <PageCard
      title="模型别名"
      description="对外 model 名到候选渠道的映射；路由按优先级/权重与 failover 执行。"
      actions={<Button variant="ghost">新建别名</Button>}
    >
      {mockModels.length === 0 ? (
        <EmptyState title="尚无模型别名">配置别名后，客户端即可用统一 model 名调用。</EmptyState>
      ) : (
        <table className={styles.table}>
          <thead>
            <tr>
              <th>别名</th>
              <th>绑定渠道</th>
              <th>说明</th>
            </tr>
          </thead>
          <tbody>
            {mockModels.map((m) => (
              <tr key={m.id}>
                <td className={styles.mono}>{m.alias}</td>
                <td className={styles.chips}>
                  {m.channel_ids.map((id) => (
                    <Badge key={id} tone="neutral">
                      {id}
                    </Badge>
                  ))}
                </td>
                <td>{m.description}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </PageCard>
  )
}

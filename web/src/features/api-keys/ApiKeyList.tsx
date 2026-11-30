import { useState } from 'react'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import { Modal } from '../../components/ui/Modal'
import { PageCard } from '../../components/ui/PageCard'
import { TextField } from '../../components/ui/TextField'
import { createMockKey, mockKeys, revokeMockKey } from '../../mocks/data'
import type { ApiKey } from '../../types/api'
import styles from './ApiKeyList.module.css'

export function ApiKeyList() {
  const [keys, setKeys] = useState<ApiKey[]>(() => [...mockKeys])
  const [creating, setCreating] = useState(false)
  const [name, setName] = useState('新 Key')
  const [plaintext, setPlaintext] = useState<string | null>(null)

  function refresh() {
    setKeys([...mockKeys])
  }

  function onCreate() {
    const result = createMockKey(name.trim() || '未命名 Key')
    setPlaintext(result.plaintext)
    setCreating(false)
    setName('新 Key')
    refresh()
  }

  function onRevoke(id: string) {
    revokeMockKey(id)
    refresh()
  }

  return (
    <>
      <PageCard
        title="API Keys"
        description="列表仅显示前缀与状态。明文仅在创建时展示一次。"
        actions={<Button onClick={() => setCreating(true)}>创建 Key</Button>}
      >
        {keys.length === 0 ? (
          <EmptyState title="尚无 API Key">创建后用于调用数据面 `/v1/*`。</EmptyState>
        ) : (
          <ul className={styles.list}>
            {keys.map((key) => (
              <li key={key.id} className={styles.item}>
                <div>
                  <strong>{key.name}</strong>
                  <p className={styles.mono}>{key.prefix}…</p>
                </div>
                <div className={styles.actions}>
                  <Badge tone={key.status === 'active' ? 'success' : 'neutral'}>
                    {key.status === 'active' ? '有效' : '已吊销'}
                  </Badge>
                  {key.status === 'active' ? (
                    <Button variant="ghost" onClick={() => onRevoke(key.id)}>
                      吊销
                    </Button>
                  ) : null}
                </div>
              </li>
            ))}
          </ul>
        )}
      </PageCard>

      {creating ? (
        <Modal
          title="创建 API Key"
          onClose={() => setCreating(false)}
          footer={
            <>
              <Button variant="ghost" onClick={() => setCreating(false)}>
                取消
              </Button>
              <Button onClick={onCreate}>创建</Button>
            </>
          }
        >
          <TextField label="名称" value={name} onChange={(e) => setName(e.target.value)} />
        </Modal>
      ) : null}

      {plaintext ? (
        <Modal
          title="请立即复制密钥"
          onClose={() => setPlaintext(null)}
          footer={<Button onClick={() => setPlaintext(null)}>我已保存</Button>}
        >
          <p className={styles.warn}>关闭后将无法再次查看明文。</p>
          <code className={styles.secret}>{plaintext}</code>
        </Modal>
      ) : null}
    </>
  )
}

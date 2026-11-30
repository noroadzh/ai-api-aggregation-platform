import { useCallback, useEffect, useState } from 'react'
import { api } from '../../api/client'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import { Modal } from '../../components/ui/Modal'
import { PageCard } from '../../components/ui/PageCard'
import { TextField } from '../../components/ui/TextField'
import type { ApiKey } from '../../types/api'
import styles from './ApiKeyList.module.css'

export function ApiKeyList() {
  const [keys, setKeys] = useState<ApiKey[]>([])
  const [error, setError] = useState<string | null>(null)
  const [creating, setCreating] = useState(false)
  const [name, setName] = useState('新 Key')
  const [plaintext, setPlaintext] = useState<string | null>(null)

  const load = useCallback(() => {
    api
      .get<ApiKey[]>('/api/tenant/keys')
      .then((data) => {
        setKeys(data)
        setError(null)
      })
      .catch((err: Error) => setError(err.message))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  async function onCreate() {
    const res = await api.post<{ key: ApiKey; plaintext: string }>('/api/tenant/keys', {
      name: name.trim() || '未命名 Key',
    })
    setPlaintext(res.plaintext)
    setCreating(false)
    setName('新 Key')
    load()
  }

  async function onRevoke(id: string) {
    await api.post(`/api/tenant/keys/${id}/revoke`)
    load()
  }

  return (
    <>
      <PageCard
        title="API Keys"
        description="列表仅显示前缀。明文仅在创建时返回一次。"
        actions={<Button onClick={() => setCreating(true)}>创建 Key</Button>}
      >
        {error ? <p className={styles.hint}>{error}</p> : null}
        {!error && keys.length === 0 ? <EmptyState title="尚无 API Key">创建后用于调用 `/v1/*`。</EmptyState> : null}
        {keys.length > 0 ? (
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
                    <Button variant="ghost" onClick={() => void onRevoke(key.id)}>
                      吊销
                    </Button>
                  ) : null}
                </div>
              </li>
            ))}
          </ul>
        ) : null}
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
              <Button onClick={() => void onCreate()}>创建</Button>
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

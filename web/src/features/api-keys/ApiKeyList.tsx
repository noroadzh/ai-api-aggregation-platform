import { useCallback, useEffect, useState } from 'react'
import { api } from '../../api/client'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import { Modal } from '../../components/ui/Modal'
import { PageCard } from '../../components/ui/PageCard'
import { TextField } from '../../components/ui/TextField'
import type { ApiKey, Project } from '../../types/api'
import styles from './ApiKeyList.module.css'

type KeyForm = {
  name: string
  project_id: string
  max_requests: string
  max_tokens: string
  max_amount_micro: string
  allowed_models: string
  allowed_ips: string
  expires_at: string
  status: string
}

const emptyForm = (): KeyForm => ({
  name: '新 Key',
  project_id: '',
  max_requests: '0',
  max_tokens: '0',
  max_amount_micro: '0',
  allowed_models: '',
  allowed_ips: '',
  expires_at: '',
  status: 'active',
})

function splitCSV(s: string): string[] {
  return s
    .split(/[,，\s]+/)
    .map((x) => x.trim())
    .filter(Boolean)
}

function formatMicro(n: number): string {
  return (n / 1_000_000).toFixed(4)
}

/** RFC3339 → datetime-local value (local wall clock). */
function toDatetimeLocal(iso: string): string {
  if (!iso) return ''
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

/** datetime-local → RFC3339 UTC for API. */
function fromDatetimeLocal(local: string): string {
  if (!local.trim()) return ''
  const d = new Date(local)
  if (Number.isNaN(d.getTime())) return ''
  return d.toISOString()
}

function statusTone(status: string): 'success' | 'neutral' | 'accent' {
  if (status === 'active') return 'success'
  if (status === 'disabled') return 'accent'
  return 'neutral'
}

function statusLabel(status: string): string {
  if (status === 'active') return '有效'
  if (status === 'disabled') return '已停用'
  if (status === 'revoked') return '已吊销'
  return status
}

export function ApiKeyList() {
  const [keys, setKeys] = useState<ApiKey[]>([])
  const [projects, setProjects] = useState<Project[]>([])
  const [error, setError] = useState<string | null>(null)
  const [creating, setCreating] = useState(false)
  const [editing, setEditing] = useState<ApiKey | null>(null)
  const [form, setForm] = useState<KeyForm>(emptyForm)
  const [plaintext, setPlaintext] = useState<string | null>(null)

  const load = useCallback(() => {
    api
      .get<ApiKey[]>('/api/tenant/keys')
      .then((data) => {
        setKeys(data)
        setError(null)
      })
      .catch((err: Error) => setError(err.message))
    api
      .get<Project[]>('/api/tenant/projects')
      .then(setProjects)
      .catch(() => setProjects([]))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  function openCreate() {
    setForm(emptyForm())
    setCreating(true)
  }

  function openEdit(key: ApiKey) {
    setForm({
      name: key.name,
      project_id: key.project_id ?? '',
      max_requests: String(key.max_requests ?? 0),
      max_tokens: String(key.max_tokens ?? 0),
      max_amount_micro: String(key.max_amount_micro ?? 0),
      allowed_models: (key.allowed_models ?? []).join(', '),
      allowed_ips: (key.allowed_ips ?? []).join(', '),
      expires_at: toDatetimeLocal(key.expires_at ?? ''),
      status: key.status === 'disabled' ? 'disabled' : 'active',
    })
    setEditing(key)
  }

  function payloadFromForm() {
    const expires = fromDatetimeLocal(form.expires_at)
    return {
      name: form.name.trim() || '未命名 Key',
      project_id: form.project_id || undefined,
      max_requests: Number(form.max_requests) || 0,
      max_tokens: Number(form.max_tokens) || 0,
      max_amount_micro: Number(form.max_amount_micro) || 0,
      allowed_models: splitCSV(form.allowed_models),
      allowed_ips: splitCSV(form.allowed_ips),
      expires_at: expires || undefined,
      status: form.status,
    }
  }

  async function onCreate() {
    const res = await api.post<{ key: ApiKey; plaintext: string }>('/api/tenant/keys', payloadFromForm())
    setPlaintext(res.plaintext)
    setCreating(false)
    setForm(emptyForm())
    load()
  }

  async function onUpdate() {
    if (!editing) return
    await api.patch(`/api/tenant/keys/${editing.id}`, payloadFromForm())
    setEditing(null)
    load()
  }

  async function onRevoke(id: string) {
    await api.post(`/api/tenant/keys/${id}/revoke`)
    load()
  }

  const formFields = (
    <>
      <TextField label="名称" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
      <label className={styles.field}>
        <span>绑定项目（可选）</span>
        <select
          className={styles.select}
          value={form.project_id}
          onChange={(e) => setForm({ ...form, project_id: e.target.value })}
        >
          <option value="">不绑定</option>
          {projects.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name} ({p.id})
            </option>
          ))}
        </select>
      </label>
      <TextField
        label="请求上限（0=不限）"
        value={form.max_requests}
        onChange={(e) => setForm({ ...form, max_requests: e.target.value })}
      />
      <TextField
        label="Token 上限（0=不限）"
        value={form.max_tokens}
        onChange={(e) => setForm({ ...form, max_tokens: e.target.value })}
      />
      <TextField
        label="金额上限 micro（0=不限）"
        value={form.max_amount_micro}
        onChange={(e) => setForm({ ...form, max_amount_micro: e.target.value })}
      />
      <TextField
        label="允许模型（逗号分隔，空=全部）"
        value={form.allowed_models}
        onChange={(e) => setForm({ ...form, allowed_models: e.target.value })}
      />
      <TextField
        label="允许 IP（逗号分隔，空=全部）"
        value={form.allowed_ips}
        onChange={(e) => setForm({ ...form, allowed_ips: e.target.value })}
      />
      <TextField
        label="过期时间（可选）"
        type="datetime-local"
        value={form.expires_at}
        onChange={(e) => setForm({ ...form, expires_at: e.target.value })}
      />
    </>
  )

  return (
    <>
      <PageCard
        title="API Keys"
        description="每令牌可见用量与额度；可配置模型/IP/过期/启停（对齐 NewAPI 令牌治理行为）。"
        actions={<Button onClick={openCreate}>创建 Key</Button>}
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
                  {key.project_id ? <p className={styles.mono}>项目 {key.project_id}</p> : null}
                  <p className={styles.stats}>
                    用量 {key.used_requests ?? 0} 次 · {key.used_tokens ?? 0} tokens ·{' '}
                    {formatMicro(key.used_amount_micro ?? 0)}
                    {key.max_tokens > 0 ? ` / ${key.max_tokens} tok` : ''}
                    {key.max_amount_micro > 0 ? ` / ${formatMicro(key.max_amount_micro)}` : ''}
                  </p>
                  {key.last_used_at ? <p className={styles.mono}>最近 {key.last_used_at}</p> : null}
                </div>
                <div className={styles.actions}>
                  <Badge tone={statusTone(key.status)}>{statusLabel(key.status)}</Badge>
                  {key.status !== 'revoked' ? (
                    <Button variant="ghost" onClick={() => openEdit(key)}>
                      编辑
                    </Button>
                  ) : null}
                  {key.status === 'active' || key.status === 'disabled' ? (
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
          {formFields}
        </Modal>
      ) : null}

      {editing ? (
        <Modal
          title="编辑令牌"
          onClose={() => setEditing(null)}
          footer={
            <>
              <Button variant="ghost" onClick={() => setEditing(null)}>
                取消
              </Button>
              <Button onClick={() => void onUpdate()}>保存</Button>
            </>
          }
        >
          {formFields}
          <label className={styles.field}>
            <span>状态</span>
            <select
              className={styles.select}
              value={form.status}
              onChange={(e) => setForm({ ...form, status: e.target.value })}
            >
              <option value="active">有效</option>
              <option value="disabled">停用</option>
            </select>
          </label>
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

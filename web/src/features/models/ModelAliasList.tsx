import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { api } from '../../api/client'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import { PageCard } from '../../components/ui/PageCard'
import { TextField } from '../../components/ui/TextField'
import type { ModelAlias } from '../../types/api'
import styles from './ModelAliasList.module.css'

const emptyForm = { alias: '', channel_ids: '', description: '' }

export function ModelAliasList() {
  const [models, setModels] = useState<ModelAlias[]>([])
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [editing, setEditing] = useState(false)
  const [form, setForm] = useState(emptyForm)

  const load = useCallback(() => {
    api
      .get<ModelAlias[]>('/api/admin/model-aliases')
      .then((data) => {
        setModels(data)
        setError(null)
      })
      .catch((err: Error) => setError(err.message))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  function resetForm() {
    setForm(emptyForm)
    setEditing(false)
  }

  function startEdit(m: ModelAlias) {
    setEditing(true)
    setForm({
      alias: m.alias,
      channel_ids: m.channel_ids.join(', '),
      description: m.description || '',
    })
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(null)
    const channel_ids = form.channel_ids
      .split(/[,，\s]+/)
      .map((s) => s.trim())
      .filter(Boolean)
    const body = {
      alias: form.alias.trim(),
      channel_ids,
      description: form.description.trim(),
    }
    try {
      if (editing) {
        await api.put(`/api/admin/model-aliases/${encodeURIComponent(body.alias)}`, body)
      } else {
        await api.post('/api/admin/model-aliases', body)
      }
      resetForm()
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : '保存失败')
    } finally {
      setBusy(false)
    }
  }

  async function onDelete(m: ModelAlias) {
    if (!window.confirm(`删除模型别名 ${m.alias}？`)) return
    try {
      await api.delete(`/api/admin/model-aliases/${encodeURIComponent(m.alias)}`)
      if (editing && form.alias === m.alias) resetForm()
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : '删除失败')
    }
  }

  return (
    <PageCard title="模型别名" description="对外 model 名到候选渠道的映射；变更后即时刷新路由。">
      {error ? <p className={styles.hint}>{error}</p> : null}
      <form className={styles.form} onSubmit={(e) => void onSubmit(e)}>
        <TextField
          label="别名"
          value={form.alias}
          onChange={(e) => setForm({ ...form, alias: e.target.value })}
          required
          disabled={editing}
        />
        <TextField
          label="渠道 ID（逗号分隔）"
          value={form.channel_ids}
          onChange={(e) => setForm({ ...form, channel_ids: e.target.value })}
          required
        />
        <TextField
          label="说明"
          value={form.description}
          onChange={(e) => setForm({ ...form, description: e.target.value })}
        />
        <div className={styles.actions}>
          <Button disabled={busy} type="submit">
            {busy ? '保存中…' : editing ? '更新别名' : '创建别名'}
          </Button>
          {editing ? (
            <Button type="button" variant="ghost" onClick={resetForm}>
              取消
            </Button>
          ) : null}
        </div>
      </form>

      {models.length === 0 ? <EmptyState title="尚无模型别名">用上方表单创建。</EmptyState> : null}
      {models.length > 0 ? (
        <table className={styles.table}>
          <thead>
            <tr>
              <th>别名</th>
              <th>绑定渠道</th>
              <th>说明</th>
              <th />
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
                <td className={styles.rowActions}>
                  <Button variant="ghost" onClick={() => startEdit(m)}>
                    编辑
                  </Button>
                  <Button variant="ghost" onClick={() => void onDelete(m)}>
                    删除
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

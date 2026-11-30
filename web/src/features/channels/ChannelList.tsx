import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { api } from '../../api/client'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import { PageCard } from '../../components/ui/PageCard'
import { TextField } from '../../components/ui/TextField'
import type { Channel } from '../../types/api'
import styles from './ChannelList.module.css'

const emptyForm = {
  id: '',
  name: '',
  provider: 'openai',
  base_url: '',
  api_key: '',
  weight: '1',
  priority: '0',
  enabled: true,
}

export function ChannelList() {
  const [channels, setChannels] = useState<Channel[]>([])
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)
  const [busy, setBusy] = useState(false)
  const [editing, setEditing] = useState(false)
  const [form, setForm] = useState(emptyForm)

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

  function resetForm() {
    setForm(emptyForm)
    setEditing(false)
  }

  function startEdit(ch: Channel) {
    setEditing(true)
    setForm({
      id: ch.id,
      name: ch.name,
      provider: ch.provider,
      base_url: ch.base_url,
      api_key: '',
      weight: String(ch.weight),
      priority: String(ch.priority),
      enabled: ch.enabled,
    })
  }

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(null)
    const body = {
      id: form.id.trim(),
      name: form.name.trim() || form.id.trim(),
      provider: form.provider.trim(),
      base_url: form.base_url.trim(),
      api_key: form.api_key,
      weight: Number(form.weight) || 1,
      priority: Number(form.priority) || 0,
      enabled: form.enabled,
    }
    try {
      if (editing) {
        await api.put(`/api/admin/channels/${body.id}`, body)
      } else {
        await api.post('/api/admin/channels', body)
      }
      resetForm()
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : '保存失败')
    } finally {
      setBusy(false)
    }
  }

  async function onToggle(ch: Channel) {
    await api.patch(`/api/admin/channels/${ch.id}`, { enabled: !ch.enabled })
    load()
  }

  async function onDelete(ch: Channel) {
    if (!window.confirm(`删除渠道 ${ch.id}？`)) return
    try {
      await api.delete(`/api/admin/channels/${ch.id}`)
      if (editing && form.id === ch.id) resetForm()
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : '删除失败')
    }
  }

  return (
    <PageCard title="渠道" description="上游渠道 CRUD；密钥仅写入时提交，列表不回显。启停即时影响路由。">
      {error ? <p className={styles.hint}>{error}</p> : null}
      <form className={styles.form} onSubmit={(e) => void onSubmit(e)}>
        <TextField
          label="ID"
          value={form.id}
          onChange={(e) => setForm({ ...form, id: e.target.value })}
          required
          disabled={editing}
        />
        <TextField label="名称" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
        <label className={styles.selectLabel}>
          供应商
          <select
            className={styles.select}
            value={form.provider}
            onChange={(e) => setForm({ ...form, provider: e.target.value })}
          >
            <option value="openai">openai</option>
            <option value="anthropic">anthropic</option>
          </select>
        </label>
        <TextField
          label="Base URL"
          value={form.base_url}
          onChange={(e) => setForm({ ...form, base_url: e.target.value })}
          required
        />
        <TextField
          label={editing ? 'API Key（留空保留）' : 'API Key'}
          type="password"
          value={form.api_key}
          onChange={(e) => setForm({ ...form, api_key: e.target.value })}
          required={!editing}
        />
        <TextField
          label="权重"
          value={form.weight}
          onChange={(e) => setForm({ ...form, weight: e.target.value })}
          inputMode="numeric"
        />
        <TextField
          label="优先级"
          value={form.priority}
          onChange={(e) => setForm({ ...form, priority: e.target.value })}
          inputMode="numeric"
        />
        <label className={styles.checkLabel}>
          <input
            type="checkbox"
            checked={form.enabled}
            onChange={(e) => setForm({ ...form, enabled: e.target.checked })}
          />
          启用
        </label>
        <div className={styles.actions}>
          <Button disabled={busy} type="submit">
            {busy ? '保存中…' : editing ? '更新渠道' : '创建渠道'}
          </Button>
          {editing ? (
            <Button type="button" variant="ghost" onClick={resetForm}>
              取消
            </Button>
          ) : null}
        </div>
      </form>

      {loading ? <p className={styles.muted}>加载中…</p> : null}
      {!loading && !error && channels.length === 0 ? (
        <EmptyState title="尚无渠道">用上方表单创建，或从 YAML 启动种子。</EmptyState>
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
                <td>
                  <strong>{ch.name}</strong>
                  <div className={styles.mono}>{ch.id}</div>
                </td>
                <td>
                  <Badge tone="accent">{ch.provider}</Badge>
                </td>
                <td className={styles.mono}>{ch.base_url}</td>
                <td>{ch.weight}</td>
                <td>{ch.priority}</td>
                <td>
                  <Badge tone={ch.enabled ? 'success' : 'neutral'}>{ch.enabled ? '启用' : '停用'}</Badge>
                </td>
                <td className={styles.rowActions}>
                  <Button variant="ghost" onClick={() => startEdit(ch)}>
                    编辑
                  </Button>
                  <Button variant="ghost" onClick={() => void onToggle(ch)}>
                    {ch.enabled ? '停用' : '启用'}
                  </Button>
                  <Button variant="ghost" onClick={() => void onDelete(ch)}>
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

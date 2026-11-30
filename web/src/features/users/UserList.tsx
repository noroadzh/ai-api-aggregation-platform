import { useEffect, useState, type FormEvent } from 'react'
import { api } from '../../api/client'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import { PageCard } from '../../components/ui/PageCard'
import { TextField } from '../../components/ui/TextField'
import type { ConsoleUser, Role } from '../auth/types'
import { ROLE_LABEL } from '../auth/types'
import styles from './UserList.module.css'

export function UserList() {
  const [rows, setRows] = useState<ConsoleUser[]>([])
  const [error, setError] = useState<string | null>(null)
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [role, setRole] = useState<Role>('user')
  const [balance, setBalance] = useState('0')
  const [busy, setBusy] = useState(false)

  function load() {
    api
      .get<ConsoleUser[]>('/api/admin/users')
      .then(setRows)
      .catch((err: Error) => setError(err.message))
  }

  useEffect(() => {
    load()
  }, [])

  async function onCreate(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await api.post('/api/admin/users', {
        username: username.trim(),
        password,
        display_name: displayName.trim() || username.trim(),
        role,
        balance_micro: Math.round(Number(balance || '0') * 1_000_000),
      })
      setUsername('')
      setPassword('')
      setDisplayName('')
      setBalance('0')
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : '创建失败')
    } finally {
      setBusy(false)
    }
  }

  async function toggleStatus(u: ConsoleUser) {
    const next = u.status === 'active' ? 'disabled' : 'active'
    try {
      await api.patch(`/api/admin/users/${u.id}`, { status: next })
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : '更新失败')
    }
  }

  async function adjust(u: ConsoleUser, yuan: string) {
    const delta = Math.round(Number(yuan || '0') * 1_000_000)
    if (!delta) return
    try {
      await api.post(`/api/admin/users/${u.id}/adjust`, { delta_micro: delta, note: 'console' })
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : '调账失败')
    }
  }

  return (
    <PageCard title="用户管理" description="创建用户、启停账号、查看余额。">
      {error ? <p className={styles.hint}>{error}</p> : null}
      <form className={styles.form} onSubmit={(e) => void onCreate(e)}>
        <TextField label="用户名" value={username} onChange={(e) => setUsername(e.target.value)} required />
        <TextField label="密码" type="password" value={password} onChange={(e) => setPassword(e.target.value)} required />
        <TextField label="显示名" value={displayName} onChange={(e) => setDisplayName(e.target.value)} />
        <label className={styles.selectLabel}>
          角色
          <select className={styles.select} value={role} onChange={(e) => setRole(e.target.value as Role)}>
            <option value="user">用户</option>
            <option value="admin">管理员</option>
          </select>
        </label>
        <TextField
          label="初始余额（元）"
          value={balance}
          onChange={(e) => setBalance(e.target.value)}
          inputMode="decimal"
        />
        <Button disabled={busy} type="submit">
          {busy ? '创建中…' : '创建用户'}
        </Button>
      </form>

      {rows.length === 0 ? <EmptyState title="暂无用户">创建后将显示在此。</EmptyState> : null}
      {rows.length > 0 ? (
        <table className={styles.table}>
          <thead>
            <tr>
              <th>用户名</th>
              <th>角色</th>
              <th>租户</th>
              <th>余额</th>
              <th>状态</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {rows.map((u) => (
              <tr key={u.id}>
                <td>
                  <strong>{u.display_name || u.username}</strong>
                  <div className={styles.mono}>{u.username}</div>
                </td>
                <td>{ROLE_LABEL[u.role] ?? u.role}</td>
                <td className={styles.mono}>{u.tenant_id}</td>
                <td>
                  {u.currency} {(u.balance_micro / 1_000_000).toFixed(2)}
                </td>
                <td>
                  <Badge tone={u.status === 'active' ? 'success' : 'neutral'}>{u.status}</Badge>
                </td>
                <td className={styles.rowActions}>
                  <Button variant="ghost" onClick={() => void toggleStatus(u)}>
                    {u.status === 'active' ? '停用' : '启用'}
                  </Button>
                  <Button variant="ghost" onClick={() => void adjust(u, '10')}>
                    +10
                  </Button>
                  <Button variant="ghost" onClick={() => void adjust(u, '-10')}>
                    -10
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

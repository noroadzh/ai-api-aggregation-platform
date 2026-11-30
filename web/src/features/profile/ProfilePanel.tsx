import { useEffect, useState, type FormEvent } from 'react'
import { api } from '../../api/client'
import { Button } from '../../components/ui/Button'
import { PageCard } from '../../components/ui/PageCard'
import { TextField } from '../../components/ui/TextField'
import type { ConsoleUser } from '../auth/types'
import { ROLE_LABEL } from '../auth/types'
import styles from './ProfilePanel.module.css'

export function ProfilePanel() {
  const [user, setUser] = useState<ConsoleUser | null>(null)
  const [displayName, setDisplayName] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [ok, setOk] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [redeemCode, setRedeemCode] = useState('')

  function reloadMe() {
    api
      .get<ConsoleUser>('/api/auth/me')
      .then((u) => {
        setUser(u)
        setDisplayName(u.display_name)
      })
      .catch((err: Error) => setError(err.message))
  }

  useEffect(() => {
    reloadMe()
  }, [])

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(null)
    setOk(null)
    try {
      const body: { display_name?: string; password?: string } = { display_name: displayName }
      if (password) body.password = password
      const next = await api.patch<ConsoleUser>('/api/auth/me', body)
      setUser(next)
      setPassword('')
      setOk('已保存')
    } catch (err) {
      setError(err instanceof Error ? err.message : '保存失败')
    } finally {
      setBusy(false)
    }
  }

  return (
    <PageCard title="个人中心" description="查看余额与账号资料。">
      {error ? <p className={styles.hint}>{error}</p> : null}
      {ok ? <p className={styles.ok}>{ok}</p> : null}
      {user ? (
        <div className={styles.grid}>
          <div>
            <span>用户名</span>
            <strong>{user.username}</strong>
          </div>
          <div>
            <span>角色</span>
            <strong>{ROLE_LABEL[user.role] ?? user.role}</strong>
          </div>
          <div>
            <span>租户</span>
            <strong className={styles.mono}>{user.tenant_id}</strong>
          </div>
          <div>
            <span>余额</span>
            <strong>
              {user.currency} {(user.balance_micro / 1_000_000).toFixed(2)}
            </strong>
          </div>
        </div>
      ) : null}
      <form className={styles.form} onSubmit={(e) => void onSubmit(e)}>
        <TextField label="显示名" value={displayName} onChange={(e) => setDisplayName(e.target.value)} />
        <TextField
          label="新密码（留空不改）"
          type="password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          autoComplete="new-password"
        />
        <Button disabled={busy} type="submit">
          {busy ? '保存中…' : '保存'}
        </Button>
      </form>
      {user?.role === 'user' ? (
        <form
          className={styles.form}
          onSubmit={(e) => {
            e.preventDefault()
            void (async () => {
              setBusy(true)
              setError(null)
              setOk(null)
              try {
                await api.post('/api/tenant/wallet/redeem', { code: redeemCode.trim() })
                setRedeemCode('')
                setOk('兑换成功')
                reloadMe()
              } catch (err) {
                setError(err instanceof Error ? err.message : '兑换失败')
              } finally {
                setBusy(false)
              }
            })()
          }}
        >
          <TextField label="充值码" value={redeemCode} onChange={(e) => setRedeemCode(e.target.value)} required />
          <Button disabled={busy} type="submit">
            兑换
          </Button>
        </form>
      ) : null}
    </PageCard>
  )
}

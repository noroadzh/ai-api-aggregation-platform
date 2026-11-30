import { useEffect, useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { api } from '../../api/client'
import { Button } from '../../components/ui/Button'
import { PageCard } from '../../components/ui/PageCard'
import { TextField } from '../../components/ui/TextField'
import { useAuth } from './AuthContext'
import { ROLE_HOME } from './types'
import styles from './LoginPanel.module.css'

type Mode = 'login' | 'register'

export function LoginPanel() {
  const { login, register, session } = useAuth()
  const navigate = useNavigate()
  const [mode, setMode] = useState<Mode>('login')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [allowRegister, setAllowRegister] = useState(false)
  const [oidcURL, setOidcURL] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    api
      .get<{ allow_register: boolean; oidc_enabled?: boolean; oidc_login_url?: string }>('/api/auth/config')
      .then((c) => {
        setAllowRegister(!!c.allow_register)
        setOidcURL(c.oidc_enabled && c.oidc_login_url ? c.oidc_login_url : null)
      })
      .catch(() => setAllowRegister(false))
  }, [])

  useEffect(() => {
    if (session) navigate(ROLE_HOME[session.role], { replace: true })
  }, [session, navigate])

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      if (mode === 'login') {
        await login(username.trim(), password)
      } else {
        await register(username.trim(), password, displayName.trim() || undefined)
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : '操作失败')
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className={styles.wrap}>
      <PageCard
        title="聚合平台"
        description={mode === 'login' ? '使用账号密码登录控制台。' : '创建用户账号（自助注册）。'}
      >
        {allowRegister ? (
          <div className={styles.tabs}>
            <button
              type="button"
              className={mode === 'login' ? styles.tabActive : styles.tab}
              onClick={() => setMode('login')}
            >
              登录
            </button>
            <button
              type="button"
              className={mode === 'register' ? styles.tabActive : styles.tab}
              onClick={() => setMode('register')}
            >
              注册
            </button>
          </div>
        ) : null}
        {error ? <p className={styles.error}>{error}</p> : null}
        <form className={styles.form} onSubmit={(e) => void onSubmit(e)}>
          <TextField
            label="用户名"
            name="username"
            autoComplete="username"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            required
          />
          {mode === 'register' ? (
            <TextField
              label="显示名（可选）"
              name="displayName"
              value={displayName}
              onChange={(e) => setDisplayName(e.target.value)}
            />
          ) : null}
          <TextField
            label="密码"
            name="password"
            type="password"
            autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
          />
          <Button disabled={busy || !username || !password} type="submit">
            {busy ? '提交中…' : mode === 'login' ? '登录' : '注册并进入'}
          </Button>
        </form>
        {oidcURL ? (
          <p className={styles.hint}>
            <a href={oidcURL}>使用企业 OIDC 登录</a>
          </p>
        ) : null}
        <p className={styles.hint}>
          演示：admin / admin-demo（管理）；user / user-demo（用户）
          {!allowRegister ? ' · 当前未开放注册' : ''}
        </p>
      </PageCard>
    </div>
  )
}

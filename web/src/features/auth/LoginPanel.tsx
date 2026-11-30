import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Button } from '../../components/ui/Button'
import { PageCard } from '../../components/ui/PageCard'
import { useAuth } from './AuthContext'
import type { Role } from './types'
import { DEMO_CREDENTIALS, ROLE_HOME, ROLE_LABEL } from './types'
import styles from './LoginPanel.module.css'

const options: { role: Role; hint: string }[] = [
  { role: 'operator', hint: '渠道、模型别名、平台用量' },
  { role: 'tenant', hint: 'API Keys、用量、账单' },
]

export function LoginPanel() {
  const { login } = useAuth()
  const navigate = useNavigate()
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState<Role | null>(null)

  async function enter(role: Role) {
    setBusy(role)
    setError(null)
    try {
      await login(role)
      navigate(ROLE_HOME[role], { replace: true })
    } catch (err) {
      setError(
        err instanceof Error
          ? `${err.message}（请先启动 Gateway；演示账号 ${DEMO_CREDENTIALS[role].username}/${DEMO_CREDENTIALS[role].password}）`
          : '登录失败',
      )
    } finally {
      setBusy(null)
    }
  }

  return (
    <div className={styles.wrap}>
      <PageCard title="进入控制台" description="调用控制面登录接口获取会话。需本机 Gateway :8080 可用。">
        {error ? <p className={styles.error}>{error}</p> : null}
        <div className={styles.grid}>
          {options.map((opt) => (
            <div key={opt.role} className={styles.option}>
              <strong>{ROLE_LABEL[opt.role]}</strong>
              <p>{opt.hint}</p>
              <p className={styles.cred}>
                {DEMO_CREDENTIALS[opt.role].username} / {DEMO_CREDENTIALS[opt.role].password}
              </p>
              <Button disabled={busy !== null} onClick={() => void enter(opt.role)}>
                {busy === opt.role ? '登录中…' : `以${ROLE_LABEL[opt.role]}进入`}
              </Button>
            </div>
          ))}
        </div>
      </PageCard>
    </div>
  )
}

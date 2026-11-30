import { useNavigate } from 'react-router-dom'
import { Button } from '../../components/ui/Button'
import { PageCard } from '../../components/ui/PageCard'
import { useAuth } from './AuthContext'
import type { Role } from './types'
import { ROLE_HOME, ROLE_LABEL } from './types'
import styles from './LoginPanel.module.css'

const options: { role: Role; hint: string }[] = [
  { role: 'operator', hint: '渠道、模型别名、平台用量概览' },
  { role: 'tenant', hint: 'API Keys、用量明细、账单' },
]

export function LoginPanel() {
  const { login } = useAuth()
  const navigate = useNavigate()

  function enter(role: Role) {
    login(role)
    navigate(ROLE_HOME[role], { replace: true })
  }

  return (
    <div className={styles.wrap}>
      <PageCard title="进入控制台" description="当前为 mock 会话：选择角色体验运营台或租户台。真实登录将在控制面 API 落地后替换。">
        <div className={styles.grid}>
          {options.map((opt) => (
            <div key={opt.role} className={styles.option}>
              <strong>{ROLE_LABEL[opt.role]}</strong>
              <p>{opt.hint}</p>
              <Button onClick={() => enter(opt.role)}>以{ROLE_LABEL[opt.role]}进入</Button>
            </div>
          ))}
        </div>
      </PageCard>
    </div>
  )
}

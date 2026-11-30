import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { api } from '../../api/client'
import { Badge } from '../../components/ui/Badge'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import { PageCard } from '../../components/ui/PageCard'
import { TextField } from '../../components/ui/TextField'
import styles from './WalletPanel.module.css'

type RedeemCode = {
  code: string
  amount_micro: number
  currency: string
  note: string
  status: string
  redeemed_by?: string
  created_at: string
}

export function WalletPanel() {
  const [codes, setCodes] = useState<RedeemCode[]>([])
  const [amount, setAmount] = useState('10')
  const [count, setCount] = useState('1')
  const [note, setNote] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  const load = useCallback(() => {
    api
      .get<RedeemCode[]>('/api/admin/redeem-codes')
      .then(setCodes)
      .catch((err: Error) => setError(err.message))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  async function onCreate(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await api.post('/api/admin/redeem-codes', {
        amount_micro: Math.round(Number(amount || '0') * 1_000_000),
        count: Number(count || '1'),
        note,
        currency: 'USD',
      })
      setNote('')
      load()
    } catch (err) {
      setError(err instanceof Error ? err.message : '创建失败')
    } finally {
      setBusy(false)
    }
  }

  return (
    <PageCard title="钱包 / 充值码" description="生成充值码；用户在个人中心兑换。调账见用户管理。">
      {error ? <p className={styles.hint}>{error}</p> : null}
      <form className={styles.form} onSubmit={(e) => void onCreate(e)}>
        <TextField label="面额（元）" value={amount} onChange={(e) => setAmount(e.target.value)} inputMode="decimal" />
        <TextField label="数量" value={count} onChange={(e) => setCount(e.target.value)} inputMode="numeric" />
        <TextField label="备注" value={note} onChange={(e) => setNote(e.target.value)} />
        <Button disabled={busy} type="submit">
          {busy ? '生成中…' : '生成充值码'}
        </Button>
      </form>
      {codes.length === 0 ? <EmptyState title="暂无充值码">生成后显示在此。</EmptyState> : null}
      {codes.length > 0 ? (
        <table className={styles.table}>
          <thead>
            <tr>
              <th>码</th>
              <th>面额</th>
              <th>状态</th>
              <th>兑换人</th>
            </tr>
          </thead>
          <tbody>
            {codes.map((c) => (
              <tr key={c.code}>
                <td className={styles.mono}>{c.code}</td>
                <td>
                  {c.currency} {(c.amount_micro / 1_000_000).toFixed(2)}
                </td>
                <td>
                  <Badge tone={c.status === 'unused' ? 'success' : 'neutral'}>{c.status}</Badge>
                </td>
                <td>{c.redeemed_by || '—'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      ) : null}
    </PageCard>
  )
}

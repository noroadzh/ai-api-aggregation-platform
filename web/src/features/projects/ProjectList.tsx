import { useCallback, useEffect, useState } from 'react'
import { api } from '../../api/client'
import { Button } from '../../components/ui/Button'
import { EmptyState } from '../../components/ui/EmptyState'
import { Modal } from '../../components/ui/Modal'
import { PageCard } from '../../components/ui/PageCard'
import { TextField } from '../../components/ui/TextField'
import type { Project } from '../../types/api'
import styles from './ProjectList.module.css'

export function ProjectList() {
  const [projects, setProjects] = useState<Project[]>([])
  const [error, setError] = useState<string | null>(null)
  const [creating, setCreating] = useState(false)
  const [name, setName] = useState('新项目')
  const [maxReq, setMaxReq] = useState('0')
  const [maxTok, setMaxTok] = useState('0')

  const load = useCallback(() => {
    api
      .get<Project[]>('/api/tenant/projects')
      .then((data) => {
        setProjects(data)
        setError(null)
      })
      .catch((err: Error) => setError(err.message))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  async function onCreate() {
    await api.post<Project>('/api/tenant/projects', {
      name: name.trim() || '未命名项目',
      max_requests: Number(maxReq) || 0,
      max_tokens: Number(maxTok) || 0,
    })
    setCreating(false)
    setName('新项目')
    setMaxReq('0')
    setMaxTok('0')
    load()
  }

  return (
    <>
      <PageCard
        title="项目"
        description="项目维度配额与成本归集。创建 Key 时可绑定项目。"
        actions={<Button onClick={() => setCreating(true)}>创建项目</Button>}
      >
        {error ? <p className={styles.hint}>{error}</p> : null}
        {!error && projects.length === 0 ? (
          <EmptyState title="尚无项目">创建后可为部门/产品线绑定独立配额与 Key。</EmptyState>
        ) : null}
        {projects.length > 0 ? (
          <table className={styles.table}>
            <thead>
              <tr>
                <th>名称</th>
                <th>ID</th>
                <th>请求上限</th>
                <th>Token 上限</th>
              </tr>
            </thead>
            <tbody>
              {projects.map((p) => (
                <tr key={p.id}>
                  <td>{p.name}</td>
                  <td className={styles.mono}>{p.id}</td>
                  <td>{p.max_requests || '不限'}</td>
                  <td>{p.max_tokens || '不限'}</td>
                </tr>
              ))}
            </tbody>
          </table>
        ) : null}
      </PageCard>

      {creating ? (
        <Modal
          title="创建项目"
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
          <TextField
            label="请求上限（0=不限）"
            value={maxReq}
            onChange={(e) => setMaxReq(e.target.value)}
          />
          <TextField
            label="Token 上限（0=不限）"
            value={maxTok}
            onChange={(e) => setMaxTok(e.target.value)}
          />
        </Modal>
      ) : null}
    </>
  )
}

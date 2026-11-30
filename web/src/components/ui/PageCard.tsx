import type { ReactNode } from 'react'
import styles from './PageCard.module.css'

type Props = {
  title: string
  description?: string
  actions?: ReactNode
  children?: ReactNode
}

export function PageCard({ title, description, actions, children }: Props) {
  return (
    <section className={styles.card}>
      <header className={styles.header}>
        <div>
          <h2 className={styles.title}>{title}</h2>
          {description ? <p className={styles.description}>{description}</p> : null}
        </div>
        {actions ? <div className={styles.actions}>{actions}</div> : null}
      </header>
      {children ? <div className={styles.body}>{children}</div> : null}
    </section>
  )
}

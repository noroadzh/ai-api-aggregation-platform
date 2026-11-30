import type { ReactNode } from 'react'
import styles from './Badge.module.css'

type Tone = 'neutral' | 'success' | 'danger' | 'accent'

export function Badge({ children, tone = 'neutral' }: { children: ReactNode; tone?: Tone }) {
  return <span className={`${styles.badge} ${styles[tone]}`}>{children}</span>
}

import type { InputHTMLAttributes } from 'react'
import styles from './TextField.module.css'

type Props = InputHTMLAttributes<HTMLInputElement> & {
  label: string
}

export function TextField({ label, id, className, ...rest }: Props) {
  const inputId = id ?? rest.name ?? label
  return (
    <label className={styles.field} htmlFor={inputId}>
      <span>{label}</span>
      <input id={inputId} className={[styles.input, className].filter(Boolean).join(' ')} {...rest} />
    </label>
  )
}

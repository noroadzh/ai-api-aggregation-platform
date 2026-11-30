import { Button as AntButton } from 'antd'
import type { ButtonProps as AntButtonProps } from 'antd'
import type { ReactNode } from 'react'

type Props = Omit<AntButtonProps, 'type' | 'variant'> & {
  children?: ReactNode
  variant?: 'primary' | 'ghost' | 'default'
  type?: 'button' | 'submit' | 'reset'
}

/** Thin compatibility wrapper — prefer importing Button from antd in new code. */
export function Button({ variant = 'primary', type = 'button', children, ...rest }: Props) {
  const antType = variant === 'ghost' ? 'link' : variant === 'default' ? 'default' : 'primary'
  return (
    <AntButton htmlType={type} type={antType} {...rest}>
      {children}
    </AntButton>
  )
}

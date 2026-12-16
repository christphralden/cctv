import { useState } from 'react'
import { useNavigate } from 'react-router'
import { login } from '@/lib/api'

export function useLogin() {
  const [password, setPassword] = useState('')
  const [error, setError] = useState(false)
  const [pending, setPending] = useState(false)
  const navigate = useNavigate()

  const submit = async () => {
    setPending(true)
    const ok = await login(password)
    setPending(false)
    if (ok) navigate('/')
    else setError(true)
  }
  return { password, setPassword, error, pending, submit }
}

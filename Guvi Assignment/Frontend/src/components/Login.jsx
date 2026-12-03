import React, { useState } from 'react'
const API_BASE = process.env.REACT_APP_API_URL

 const Login = ({onLogin , onSwitchSignup}) => {

    const [email , setEmail] = useState('')
    const [password, setPassword] = useState('')
    const [loading, setLoading] = useState(false)
    const [error, setError] = useState('')

    const handleLogin = async(e)=>{
        e.preventDefault()

        try{
            setLoading(true)
            setError('')

            const res = await fetch(`${API_BASE}/api/auth/login`, {
                method : 'POST',
                headers : {
                'Content-Type': 'application/json'    
                },
                body : JSON.stringify({ email, password })
            })

            const data = await res.json()

            if(!res.ok){
                throw new Error(data.error || 'Login failed')
            }

            onLogin(data.token)

        }catch(err){
            setError(err.message)
        } finally {
            setLoading(false)
        }
    }
  return (
    <div className="mx-auto mb-8 max-w-md rounded-2xl bg-white p-6 shadow">
      <h2 className="mb-5 text-2xl font-bold">Login</h2>

      <form onSubmit={handleLogin}>
        <input
          type="email"
          placeholder="Email"
          className="mb-4 w-full rounded-lg border p-3"
          value={email}
          onChange={e => setEmail(e.target.value)}
          required
        />

        <input
          type="password"
          placeholder="Password"
          className="mb-4 w-full rounded-lg border p-3"
          value={password}
          onChange={e => setPassword(e.target.value)}
          required
        />

        {error && <p className="mb-3 text-red-600">{error}</p>}

        <button
          type="submit"
          disabled={loading}
          className="w-full rounded-lg bg-violet-600 p-3 text-white"
        >
          {loading ? 'Logging in...' : 'Login'}
        </button>
      </form>

      <p className="mt-4 text-center">
        dont have an account?
        <button
          onClick={onSwitchSignup}
          className="ml-2 font-semibold text-violet-600"
        >
          sign Up
        </button>
      </p>
    </div>
  )
}

export default Login

import React from 'react'
import { useState } from 'react'
const API_BASE = process.env.REACT_APP_API_URL

 const Signup = ({onSwitchLogin }) => {

    const [name , setName] = useState('')
    const [email , setEmail] = useState('')
    const [password , setPassword] = useState('')
    const [loading , setLoading] = useState(false)
    const [error , setError] = useState('')
    const [success , setSuccess] = useState('')


    const handleSignup = async(e)=>{
        e.preventDefault()

        try{
            setLoading(true)
            setError('')
            setSuccess('')

            const res = await fetch(`${API_BASE}/api/auth/signup`, {
                method : 'POST',
                headers : {
                    'Content-Type' : 'application/json'
                },
                body: JSON.stringify({ name, email, password })
            })
            const data = await res.json()

            if(!res.ok){
                throw new Error(data.error || 'signup failed')
            }
             setSuccess('account created successfully Please login.')
             setName('')
             setEmail('')
             setPassword('')
        } catch(err){
            setError(err.message)
        } finally {
            setLoading(false)
        }
    }
  return (
     <div className="mx-auto mb-8 max-w-md rounded-2xl bg-white p-6 shadow">
      <h2 className="mb-5 text-2xl font-bold">create Account</h2>

        {/* form to enter the signup details */}
      <form onSubmit={handleSignup}>
        <input
          type="text"
          placeholder="Full Name"
          className="mb-4 w-full rounded-lg border p-3"
          value={name}
          onChange={e => setName(e.target.value)}
          required
        />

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
          placeholder="Password (minimum 8 characters)"
          className="mb-4 w-full rounded-lg border p-3"
          value={password}
          onChange={e => setPassword(e.target.value)}
          minLength={8}
          required
        />

        {error && <p className="mb-3 text-red-600">{error}</p>}
        {success && <p className="mb-3 text-green-600">{success}</p>}

        <button
          type="submit"
          disabled={loading}
          className="w-full rounded-lg bg-violet-600 p-3 text-white"
        >
          {loading ? 'creating account...' : 'sign Up'}
        </button>
      </form>

      <p className="mt-4 text-center">
        Already have an account?
        <button
          onClick={onSwitchLogin}
          className="ml-2 font-semibold text-violet-600"
        >
          Login
        </button>
      </p>
    </div>
  )
}

export default Signup

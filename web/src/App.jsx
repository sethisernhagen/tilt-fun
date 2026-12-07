import { useEffect, useState } from 'react'

// Each call goes browser -> Vite proxy -> gateway -> orders/payments or inventory.
function useApi(path) {
  const [state, setState] = useState({ loading: true })
  useEffect(() => {
    fetch(path)
      .then((r) => r.json())
      .then((data) => setState({ data }))
      .catch((error) => setState({ error: String(error) }))
  }, [path])
  return state
}

function Panel({ title, path }) {
  const { loading, data, error } = useApi(path)
  return (
    <section>
      <h2>{title}</h2>
      <code>GET {path}</code>
      <pre>{loading ? 'loading...' : error ?? JSON.stringify(data, null, 2)}</pre>
    </section>
  )
}

export default function App() {
  return (
    <main style={{ fontFamily: 'system-ui, sans-serif', maxWidth: 720, margin: '2rem auto', padding: '0 1rem' }}>
      <h1>devloop</h1>
      <Panel title="Order 1001" path="/api/orders/1001" />
      <Panel title="Inventory: widget" path="/api/inventory/widget" />
    </main>
  )
}

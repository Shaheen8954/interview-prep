import { useState, useEffect } from 'react'

export default function ScenarioList({ onStart }) {
  const [scenarios, setScenarios] = useState([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    fetch('/api/scenarios')
      .then(res => res.json())
      .then(data => {
        setScenarios(data.scenarios || [])
        setLoading(false)
      })
      .catch(() => setLoading(false))
  }, [])

  if (loading) {
    return (
      <div className="loading-screen">
        <div className="spinner"></div>
        Loading scenarios...
      </div>
    )
  }

  return (
    <>
      {/* Hero */}
      <section className="hero">
        <div className="container">
          <h1>Master DevOps by Doing</h1>
          <p>
            Broken servers. Real terminals. Fix issues in Linux, Docker, and
            Kubernetes environments — right in your browser.
          </p>
        </div>
      </section>

      {/* Scenario Cards */}
      <section className="scenarios-section">
        <div className="container">
          <h2>🔥 Available Scenarios</h2>
          <div className="scenarios-grid">
            {scenarios.map((s) => (
              <div key={s.id} className="scenario-card" onClick={() => onStart(s)}>
                <div className="scenario-header">
                  <span className="scenario-title">{s.title}</span>
                  <span className={`scenario-badge badge-${s.difficulty}`}>
                    {s.difficulty}
                  </span>
                </div>
                <p className="scenario-description">{s.description}</p>
                <div className="scenario-meta">
                  <span>⏱ {s.time_limit} min</span>
                  <span>🐧 Linux</span>
                </div>
              </div>
            ))}
          </div>
        </div>
      </section>
    </>
  )
}

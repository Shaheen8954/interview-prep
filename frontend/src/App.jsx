import { useState } from 'react'
import ScenarioList from './components/ScenarioList'
import Lab from './components/Lab'

function App() {
  const [activeSession, setActiveSession] = useState(null)
  const [activeScenario, setActiveScenario] = useState(null)

  const handleStartScenario = async (scenario) => {
    try {
      const res = await fetch(`/api/scenarios/${scenario.id}/start`, { method: 'POST' })
      if (!res.ok) throw new Error('Failed to start scenario')
      const data = await res.json()
      setActiveSession(data)
      setActiveScenario(scenario)
    } catch (err) {
      alert('Error starting scenario: ' + err.message)
    }
  }

  const handleStopSession = async () => {
    if (!activeSession) return
    try {
      await fetch(`/api/sessions/${activeSession.session_id}`, { method: 'DELETE' })
    } catch (err) {
      console.error('Error stopping session:', err)
    }
    setActiveSession(null)
    setActiveScenario(null)
  }

  return (
    <div className="app">
      {/* Navbar */}
      <nav className="navbar">
        <div className="container">
          <a
            className="navbar-brand"
            href="#"
            onClick={(e) => { e.preventDefault(); handleStopSession() }}
          >
            <span className="navbar-logo">🖥️</span>
            <div>
              <div className="navbar-title">DevOps Lab</div>
              <div className="navbar-subtitle">Practice in your browser</div>
            </div>
          </a>
          <div className="navbar-status">
            <span className="status-dot"></span>
            Docker Connected
          </div>
        </div>
      </nav>

      {/* Main Content */}
      {activeSession ? (
        <Lab
          session={activeSession}
          scenario={activeScenario}
          onStop={handleStopSession}
        />
      ) : (
        <ScenarioList onStart={handleStartScenario} />
      )}
    </div>
  )
}

export default App

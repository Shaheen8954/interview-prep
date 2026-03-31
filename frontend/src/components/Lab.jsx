import { useEffect, useRef, useState } from 'react'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import { WebLinksAddon } from '@xterm/addon-web-links'
import '@xterm/xterm/css/xterm.css'

export default function Lab({ session, scenario, onStop }) {
  const terminalRef = useRef(null)
  const termInstance = useRef(null)
  const wsRef = useRef(null)
  const [checkResult, setCheckResult] = useState(null)
  const [checking, setChecking] = useState(false)
  const [timeLeft, setTimeLeft] = useState(null)

  // Timer countdown
  useEffect(() => {
    if (!session?.expires_at) return
    const expiresAt = new Date(session.expires_at).getTime()

    const tick = () => {
      const remaining = Math.max(0, expiresAt - Date.now())
      setTimeLeft(Math.ceil(remaining / 1000))
      if (remaining <= 0) onStop()
    }

    tick()
    const interval = setInterval(tick, 1000)
    return () => clearInterval(interval)
  }, [session])

  // Initialize terminal + WebSocket
  useEffect(() => {
    if (!terminalRef.current || !session?.session_id) return

    // Create Xterm.js instance
    const term = new Terminal({
      theme: {
        background: '#0d1117',
        foreground: '#c9d1d9',
        cursor: '#58a6ff',
        cursorAccent: '#0d1117',
        selectionBackground: 'rgba(56, 139, 253, 0.3)',
        black: '#484f58',
        red: '#ff7b72',
        green: '#3fb950',
        yellow: '#d29922',
        blue: '#58a6ff',
        magenta: '#bc8cff',
        cyan: '#39d353',
        white: '#b1bac4',
      },
      fontFamily: "'JetBrains Mono', 'Fira Code', monospace",
      fontSize: 14,
      lineHeight: 1.4,
      cursorBlink: true,
      cursorStyle: 'bar',
      scrollback: 5000,
    })

    const fitAddon = new FitAddon()
    term.loadAddon(fitAddon)
    term.loadAddon(new WebLinksAddon())
    term.open(terminalRef.current)
    fitAddon.fit()
    termInstance.current = term

    // Connect WebSocket
    const protocol = window.location.protocol === 'https:' ? 'wss' : 'ws'
    const wsUrl = `${protocol}://${window.location.host}/ws/terminal/${session.session_id}`
    const ws = new WebSocket(wsUrl)
    wsRef.current = ws

    ws.binaryType = 'arraybuffer'

    ws.onopen = () => {
      term.writeln('\x1b[1;32m✓ Connected to environment\x1b[0m')
      term.writeln('\x1b[90m─────────────────────────────────────\x1b[0m')
      term.writeln('')
    }

    ws.onmessage = (event) => {
      const data = event.data instanceof ArrayBuffer
        ? new TextDecoder().decode(event.data)
        : event.data
      term.write(data)
    }

    ws.onclose = () => {
      term.writeln('')
      term.writeln('\x1b[1;31m✗ Connection closed\x1b[0m')
    }

    ws.onerror = () => {
      term.writeln('\x1b[1;31m✗ Connection error\x1b[0m')
    }

    // Send keystrokes to container
    term.onData((data) => {
      if (ws.readyState === WebSocket.OPEN) {
        ws.send(data)
      }
    })

    // Handle resize
    const handleResize = () => {
      fitAddon.fit()
    }
    window.addEventListener('resize', handleResize)

    return () => {
      window.removeEventListener('resize', handleResize)
      ws.close()
      term.dispose()
    }
  }, [session?.session_id])

  // Check solution
  const handleCheck = async () => {
    setChecking(true)
    setCheckResult(null)
    try {
      const res = await fetch(`/api/sessions/${session.session_id}/check`, {
        method: 'POST',
      })
      const data = await res.json()
      setCheckResult(data)
    } catch (err) {
      setCheckResult({ passed: false, message: 'Check failed: ' + err.message })
    }
    setChecking(false)
  }

  // Format time remaining
  const formatTime = (seconds) => {
    if (seconds == null) return '--:--'
    const m = Math.floor(seconds / 60)
    const s = seconds % 60
    return `${m}:${s.toString().padStart(2, '0')}`
  }

  return (
    <div className="lab-view">
      {/* Sidebar: scenario info */}
      <div className="lab-sidebar">
        <h2>{scenario?.title}</h2>
        <span className={`scenario-badge badge-${scenario?.difficulty}`}>
          {scenario?.difficulty}
        </span>

        <p className="lab-description">{scenario?.description}</p>

        <div className="lab-timer">
          ⏱ Time Remaining: <strong>{formatTime(timeLeft)}</strong>
        </div>

        <div className="lab-actions">
          <button
            className="btn btn-success btn-lg"
            onClick={handleCheck}
            disabled={checking}
          >
            {checking ? (
              <>
                <span className="spinner"></span> Checking...
              </>
            ) : (
              '✓ Check My Solution'
            )}
          </button>

          <button className="btn btn-danger" onClick={onStop}>
            ✕ Stop & Exit
          </button>
        </div>

        {checkResult && (
          <div className={`check-result ${checkResult.passed ? 'passed' : 'failed'}`}>
            {checkResult.passed ? '🎉' : '❌'} {checkResult.message}
          </div>
        )}
      </div>

      {/* Terminal */}
      <div className="lab-terminal">
        <div className="terminal-header">
          <div className="terminal-dots">
            <span className="terminal-dot red"></span>
            <span className="terminal-dot yellow"></span>
            <span className="terminal-dot green"></span>
          </div>
          <span className="terminal-title">
            bash — {session?.container_id || 'container'}
          </span>
        </div>
        <div className="terminal-container" ref={terminalRef}></div>
      </div>
    </div>
  )
}

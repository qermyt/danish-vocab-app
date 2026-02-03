import { useState, useEffect } from 'react'

function App() {
  const [word, setWord] = useState(null)
  const [answer, setAnswer] = useState('')
  const [result, setResult] = useState(null)
  const [loading, setLoading] = useState(true)

  const fetchWord = async () => {
    setLoading(true)
    setResult(null)
    setAnswer('')
    try {
      const response = await fetch('/api/word')
      const data = await response.json()
      setWord(data)
    } catch (error) {
      console.error('Failed to fetch word:', error)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchWord()
  }, [])

  const handleSubmit = async (e) => {
    e.preventDefault()
    if (!word || !answer.trim()) return

    try {
      const response = await fetch('/api/check', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ word_id: word.id, answer: answer.trim() })
      })
      const data = await response.json()
      setResult(data)
    } catch (error) {
      console.error('Failed to check answer:', error)
    }
  }

  const handleNext = () => {
    fetchWord()
  }

  const handleKeyDown = (e) => {
    if (e.key === 'Enter' && result) {
      handleNext()
    }
  }

  return (
    <div className="container">
      <h1>Danish-English Vocabulary</h1>
      <p className="subtitle">Translate the Danish word to English</p>

      {loading ? (
        <div className="loading">Loading...</div>
      ) : word ? (
        <div className="card">
          <div className="danish-word">{word.danish}</div>

          <form onSubmit={handleSubmit}>
            <input
              type="text"
              value={answer}
              onChange={(e) => setAnswer(e.target.value)}
              onKeyDown={handleKeyDown}
              placeholder="Type English translation"
              disabled={result !== null}
              autoFocus
            />
            {!result && (
              <button type="submit" disabled={!answer.trim()}>
                Check Answer
              </button>
            )}
          </form>

          {result && (
            <div className="result-container">
              <div className={`result ${result.correct ? 'correct' : 'incorrect'}`}>
                <div className="result-text">
                  {result.correct ? (
                    <span>Correct!</span>
                  ) : (
                  <span>
                    Incorrect. The answer is: <strong>{result.correct_answer}</strong>
                  </span>
                )}
                </div>

                <div style={{ marginTop: '12px' }}>
                  <button onClick={handleNext} className="next-button">
                    Next Word
                  </button>
                </div>
              </div>
            </div>
          )}
          </div>
      ) : (
        <div className="error">Failed to load word. Please refresh.</div>
      )}
    </div>
  )
}

export default App

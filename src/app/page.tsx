import { useState } from 'react'

export default function Home() {
  const [scores, setScores] = useState([
    { player: 'Player 1', score: 0 },
    { player: 'Player 2', score: 0 },
    { player: 'Player 3', score: 0 },
    { player: 'Player 4', score: 0 },
  ])

  const updateScore = (index, delta) => {
    setScores(prev =>
      prev.map((player, i) =>
        i === index ? { ...player, score: player.score + delta } : player
      )
    )
  }

  const resetScores = () => {
    setScores(scores.map(p => ({ ...p, score: 0 })))
  }

  return (
    <div className="min-h-screen bg-gray-900 text-white">
      <div className="container mx-auto p-8">
        <h1 className="text-4xl font-bold text-center mb-8">TI Scoreboard</h1>
        
        <div className="grid grid-cols-1 md:grid-cols-2 gap-6 mb-8">
          {scores.map((player, index) => (
            <div key={index} className="bg-gray-800 rounded-lg p-6 shadow-lg">
              <h2 className="text-2xl font-semibold mb-4">{player.player}</h2>
              <div className="text-6xl font-bold text-center mb-6">
                {player.score}
              </div>
              <div className="flex justify-center gap-2">
                <button
                  onClick={() => updateScore(index, 1)}
                  className="px-4 py-2 bg-green-600 hover:bg-green-700 rounded"
                >
                  +1
                </button>
                <button
                  onClick={() => updateScore(index, 5)}
                  className="px-4 py-2 bg-green-600 hover:bg-green-700 rounded"
                >
                  +5
                </button>
                <button
                  onClick={() => updateScore(index, -1)}
                  className="px-4 py-2 bg-red-600 hover:bg-red-700 rounded"
                >
                  -1
                </button>
                <button
                  onClick={() => updateScore(index, -5)}
                  className="px-4 py-2 bg-red-600 hover:bg-red-700 rounded"
                >
                  -5
                </button>
              </div>
            </div>
          ))}
        </div>

        <div className="text-center">
          <button
            onClick={resetScores}
            className="px-8 py-3 bg-blue-600 hover:bg-blue-700 rounded-lg font-semibold"
          >
            Reset All Scores
          </button>
        </div>
      </div>
    </div>
  )
}
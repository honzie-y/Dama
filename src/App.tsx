import { Route, Routes } from 'react-router'
import './App.css'
import Home from './pages/home/Home'
import GameIntroduction from './pages/gameintro/GameIntroduction'
import GameRule from './pages/gamerule/GameRule'
import HorseCoin from './pages/horsecoin/HorseCoin'

function App() {
  return (
    <Routes>
      <Route path="/" element={<Home />}/>
      <Route path="/game-rule" element={<GameRule />} />
      <Route path="/horse-coin" element={<HorseCoin />} />
      <Route path="/game-intro" element={<GameIntroduction />}/>
    </Routes>
  )
}

export default App

import { Route, Routes } from 'react-router'
import './App.css'
import Home from './pages/home/Home'
import GameIntroduction from './pages/game-intro/GameIntroduction'
import HorseCoin from './pages/horsecoin/HorseCoin'
import NotFound from './pages/notfound/NotFound'

function App() {
  return (
    <Routes>
      <Route path="/" element={<Home />}/>
      <Route path="/horse-coin" element={<HorseCoin />} />
      <Route path="/game-intro" element={<GameIntroduction />}/>
      <Route path="*" element={<NotFound />}/>
    </Routes>
  )
}

export default App

import { Route, Routes } from 'react-router'
import './App.css'
import Home from './pages/home/Home'
import GameIntroduction from './pages/gameintro/GameIntroduction'
import HorseCoin from './pages/horsecoin/HorseCoin'
import NotFound from './pages/notfound/NotFound'
import Auth from './pages/auth/Auth'

function App() {
  return (
    <Routes>
      <Route path="/" element={<Home />}/>
      <Route path="/auth" element={<Auth />}/>
      <Route path="/horse-coin" element={<HorseCoin />} />
      <Route path="/game-intro" element={<GameIntroduction />}/>
      <Route path="*" element={<NotFound />}/>
    </Routes>
  )
}

export default App

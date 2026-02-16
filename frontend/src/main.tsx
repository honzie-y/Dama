import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import App from './App.tsx'
import { BrowserRouter } from 'react-router'
import { AuthProvider } from './context/AuthContext.tsx'
import { Toaster } from 'react-hot-toast'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <AuthProvider>
      <BrowserRouter>
        <App />
        <Toaster
          toastOptions={{
            className: "",
            style: {
              background: "#e8daba",
              border: "groove rgba(93, 75, 33, 0.403)",
              fontFamily: "'Long Cang', cursive",
              fontSize: "1.2rem",
            }
          }}
        />
      </BrowserRouter>
    </AuthProvider>
  </StrictMode>,
)

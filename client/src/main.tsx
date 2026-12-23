import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import App from './App.tsx'
import { AuthProvider } from './context/AuthProvider.tsx'
import { DialogProvider } from './context/DialogProvider.tsx'
import { PreviewProvider } from './context/PreviewProvider.tsx'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <AuthProvider>
      <DialogProvider>
        <PreviewProvider>
          <App />
        </PreviewProvider>
      </DialogProvider>
    </AuthProvider>
  </StrictMode>,
)

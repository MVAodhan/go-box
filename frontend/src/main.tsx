import React from 'react'
import ReactDOM from 'react-dom/client'
import App from './App'
import { PreviewWindow } from './components/PreviewWindow'
// Imported through the module graph so Vite HMR-updates and cache-busts it,
// unlike a public/ stylesheet linked from index.html.
import './styles.css'

const previewUrl = new URLSearchParams(window.location.search).get('preview')

ReactDOM.createRoot(document.getElementById('root') as HTMLElement).render(
  <React.StrictMode>
    {previewUrl ? <PreviewWindow url={previewUrl} /> : <App />}
  </React.StrictMode>,
)

import { useState } from 'react'

interface Props {
  url: string
}

// PreviewWindow renders the exposed sandbox URL in a full-viewport iframe for
// the second Wails window opened after ExposePort.
export function PreviewWindow({ url }: Props) {
  const [reloadKey, setReloadKey] = useState(0)

  return (
    <div className="preview-window">
      <iframe
        key={reloadKey}
        className="preview-frame"
        src={url}
        title={url}
        allow="clipboard-read; clipboard-write"
      />
      <button
        type="button"
        className="preview-reload"
        title={`Reload ${url}`}
        onClick={() => setReloadKey((n) => n + 1)}
      >
        Reload
      </button>
    </div>
  )
}

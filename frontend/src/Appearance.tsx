import {Appearance as Kind, Mode, themes, ThemeSettings} from './themes'

type Props = {
    settings: ThemeSettings
    onChange: (s: ThemeSettings) => void
    onClose: () => void
}

export function Appearance({settings, onChange, onClose}: Props) {
    const select = (appearance: Kind) => (
        <select value={settings[appearance]} onChange={(e) => onChange({...settings, [appearance]: e.target.value})}>
            {themes.filter((t) => t.appearance === appearance).map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
        </select>
    )

    return (
        <div className="modal-backdrop" onClick={onClose}>
            <div className="modal" onClick={(e) => e.stopPropagation()}>
                <h2>Appearance</h2>
                <div className="segmented">
                    {(['system', 'light', 'dark'] as Mode[]).map((m) => (
                        <button key={m} className={settings.mode === m ? 'selected' : ''}
                                onClick={() => onChange({...settings, mode: m})}>
                            {m[0].toUpperCase() + m.slice(1)}
                        </button>
                    ))}
                </div>
                <label>Light theme{select('light')}</label>
                <label>Dark theme{select('dark')}</label>
                <div className="modal-actions">
                    <button className="primary" onClick={onClose}>Done</button>
                </div>
            </div>
        </div>
    )
}

import {FormEvent, useEffect, useState} from 'react'
import {WorkspaceOptions} from '../wailsjs/go/main/App'
import {agentsbx} from '../wailsjs/go/models'

type Props = {
    initial: {profile: string, repo: string}
    onCreate: (spec: agentsbx.Spec) => void
    onCancel: () => void
}

export function NewWorkspace({initial, onCreate, onCancel}: Props) {
    const [profiles, setProfiles] = useState<string[]>([])
    const [agents, setAgents] = useState<string[]>([])
    const [error, setError] = useState<string | null>(null)
    const [spec, setSpec] = useState({profile: initial.profile, agent: '', repo: initial.repo, branch: '', workspace: ''})

    useEffect(() => {
        WorkspaceOptions()
            .then((o) => {
                setProfiles(o.profiles ?? [])
                setAgents(o.agents ?? [])
                setSpec((s) => ({...s, profile: s.profile || o.profiles?.[0] || '', agent: o.agents?.[0] ?? ''}))
            })
            .catch((e) => setError(String(e)))
    }, [])

    const set = (key: keyof typeof spec) => (e: {target: {value: string}}) =>
        setSpec((s) => ({...s, [key]: e.target.value.trim()}))

    const submit = (e: FormEvent) => {
        e.preventDefault()
        onCreate(agentsbx.Spec.createFrom(spec))
    }

    return (
        <div className="modal-backdrop" onClick={onCancel}>
            <form className="modal" onClick={(e) => e.stopPropagation()} onSubmit={submit}>
                <h2>New workspace</h2>
                {error && <div className="error">{error}</div>}
                <label>
                    Profile
                    <select value={spec.profile} onChange={set('profile')}>
                        {profiles.map((p) => <option key={p}>{p}</option>)}
                    </select>
                </label>
                <label>
                    Agent
                    <select value={spec.agent} onChange={set('agent')}>
                        {agents.map((a) => <option key={a}>{a}</option>)}
                    </select>
                </label>
                <label>
                    Repo
                    <input value={spec.repo} onChange={set('repo')} placeholder="owner/repo" required
                           pattern="[A-Za-z0-9_.\-]+/[A-Za-z0-9_.\-]+" autoFocus={!initial.repo}/>
                </label>
                <label>
                    Branch
                    <input value={spec.branch} onChange={set('branch')} placeholder="feat/something (optional)"
                           autoFocus={!!initial.repo} pattern="[A-Za-z0-9_][A-Za-z0-9._/\-]*"/>
                </label>
                <label>
                    Workspace
                    <input value={spec.workspace} onChange={set('workspace')} placeholder="defaults to the branch"/>
                </label>
                <div className="modal-actions">
                    <button type="button" onClick={onCancel}>Cancel</button>
                    <button type="submit" className="primary" disabled={!spec.profile || !spec.agent}>Create</button>
                </div>
            </form>
        </div>
    )
}

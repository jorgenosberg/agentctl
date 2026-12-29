import {type FormEvent, useEffect, useRef, useState} from 'react'
import {Button} from '@/components/ui/button'
import {Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle} from '@/components/ui/dialog'
import {Input} from '@/components/ui/input'
import {Label} from '@/components/ui/label'
import {Select, SelectContent, SelectItem, SelectTrigger, SelectValue} from '@/components/ui/select'
import {errorText} from '@/lib/utils'
import {WorkspaceOptions} from '../bindings/github.com/jorgenosberg/agentctl/app'
import {Spec} from '../bindings/github.com/jorgenosberg/agentctl/internal/agentsbx'

type Props = {
    initial: {profile: string; repo: string}
    onCreate: (spec: Spec) => void
    onCancel: () => void
}

export function NewWorkspace({initial, onCreate, onCancel}: Props) {
    const [profiles, setProfiles] = useState<string[]>([])
    const [agents, setAgents] = useState<string[]>([])
    const [error, setError] = useState<string | null>(null)
    const [spec, setSpec] = useState({
        profile: initial.profile,
        agent: '',
        repo: initial.repo,
        branch: '',
        workspace: '',
    })
    const repoRef = useRef<HTMLInputElement>(null)
    const branchRef = useRef<HTMLInputElement>(null)

    useEffect(() => {
        WorkspaceOptions()
            .then((o) => {
                setProfiles(o.profiles ?? [])
                setAgents(o.agents ?? [])
                setSpec((s) => ({...s, profile: s.profile || o.profiles?.[0] || '', agent: o.agents?.[0] ?? ''}))
            })
            .catch((e) => setError(errorText(e)))
    }, [])

    const set = (key: keyof typeof spec) => (value: string) => setSpec((s) => ({...s, [key]: value.trim()}))

    const submit = (e: FormEvent) => {
        e.preventDefault()
        onCreate(Spec.createFrom(spec))
    }

    const choice = (key: 'profile' | 'agent', label: string, options: string[]) => (
        <div className="grid gap-2">
            <Label htmlFor={key}>{label}</Label>
            <Select value={spec[key]} onValueChange={set(key)}>
                <SelectTrigger id={key} className="w-full">
                    <SelectValue />
                </SelectTrigger>
                <SelectContent>
                    {options.map((o) => (
                        <SelectItem key={o} value={o}>
                            {o}
                        </SelectItem>
                    ))}
                </SelectContent>
            </Select>
        </div>
    )

    return (
        <Dialog open onOpenChange={(open) => !open && onCancel()}>
            <DialogContent
                className="sm:max-w-md"
                onOpenAutoFocus={(e) => {
                    // The repo is usually prefilled from its group, so start at the branch then.
                    e.preventDefault()
                    ;(initial.repo ? branchRef : repoRef).current?.focus()
                }}
            >
                <form onSubmit={submit} className="grid gap-5">
                    <DialogHeader>
                        <DialogTitle>New workspace</DialogTitle>
                        <DialogDescription>
                            Each workspace is a sandbox with its own clone of the repo.
                        </DialogDescription>
                    </DialogHeader>
                    {error && (
                        <p className="rounded-md bg-destructive/10 px-3 py-2 text-sm text-destructive select-text">
                            {error}
                        </p>
                    )}
                    <div className="grid grid-cols-2 gap-3">
                        {choice('profile', 'Profile', profiles)}
                        {choice('agent', 'Agent', agents)}
                    </div>
                    <div className="grid gap-2">
                        <Label htmlFor="repo">Repo</Label>
                        <Input
                            id="repo"
                            ref={repoRef}
                            value={spec.repo}
                            onChange={(e) => set('repo')(e.target.value)}
                            placeholder="owner/repo"
                            required
                            pattern="[A-Za-z0-9_.\-]+/[A-Za-z0-9_.\-]+"
                            className="font-mono"
                        />
                    </div>
                    <div className="grid grid-cols-2 gap-3">
                        <div className="grid gap-2">
                            <Label htmlFor="branch">Branch</Label>
                            <Input
                                id="branch"
                                ref={branchRef}
                                value={spec.branch}
                                onChange={(e) => set('branch')(e.target.value)}
                                placeholder="optional"
                                pattern="[A-Za-z0-9_][A-Za-z0-9._/\-]*"
                                className="font-mono"
                            />
                        </div>
                        <div className="grid gap-2">
                            <Label htmlFor="workspace">Workspace</Label>
                            <Input
                                id="workspace"
                                value={spec.workspace}
                                onChange={(e) => set('workspace')(e.target.value)}
                                placeholder="defaults to branch"
                                className="font-mono"
                            />
                        </div>
                    </div>
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={onCancel}>
                            Cancel
                        </Button>
                        <Button type="submit" disabled={!spec.profile || !spec.agent}>
                            Create
                        </Button>
                    </DialogFooter>
                </form>
            </DialogContent>
        </Dialog>
    )
}

import {Monitor, Moon, Sun} from 'lucide-react'
import {Button} from '@/components/ui/button'
import {Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle} from '@/components/ui/dialog'
import {Label} from '@/components/ui/label'
import {Select, SelectContent, SelectItem, SelectTrigger, SelectValue} from '@/components/ui/select'
import {ToggleGroup, ToggleGroupItem} from '@/components/ui/toggle-group'
import {type Appearance as Kind, type Mode, type ThemeSettings, themes} from './themes'

type Props = {
    settings: ThemeSettings
    onChange: (s: ThemeSettings) => void
    onClose: () => void
}

const modes: {mode: Mode; label: string; icon: typeof Sun}[] = [
    {mode: 'system', label: 'System', icon: Monitor},
    {mode: 'light', label: 'Light', icon: Sun},
    {mode: 'dark', label: 'Dark', icon: Moon},
]

export function Appearance({settings, onChange, onClose}: Props) {
    const select = (appearance: Kind) => (
        <div className="grid gap-2">
            <Label htmlFor={`theme-${appearance}`}>{appearance === 'light' ? 'Light' : 'Dark'} theme</Label>
            <Select value={settings[appearance]} onValueChange={(v) => onChange({...settings, [appearance]: v})}>
                <SelectTrigger id={`theme-${appearance}`} className="w-full">
                    <SelectValue />
                </SelectTrigger>
                <SelectContent>
                    {themes
                        .filter((t) => t.appearance === appearance)
                        .map((t) => (
                            <SelectItem key={t.id} value={t.id}>
                                {t.name}
                            </SelectItem>
                        ))}
                </SelectContent>
            </Select>
        </div>
    )

    return (
        <Dialog open onOpenChange={(open) => !open && onClose()}>
            <DialogContent className="sm:max-w-sm">
                <DialogHeader>
                    <DialogTitle>Appearance</DialogTitle>
                    <DialogDescription>Each theme colors the whole app, terminals included.</DialogDescription>
                </DialogHeader>
                <div className="grid gap-5">
                    <ToggleGroup
                        type="single"
                        variant="outline"
                        className="w-full"
                        value={settings.mode}
                        onValueChange={(m) => m && onChange({...settings, mode: m as Mode})}
                    >
                        {modes.map(({mode, label, icon: Icon}) => (
                            <ToggleGroupItem key={mode} value={mode} className="flex-1">
                                <Icon />
                                {label}
                            </ToggleGroupItem>
                        ))}
                    </ToggleGroup>
                    {select('light')}
                    {select('dark')}
                </div>
                <DialogFooter>
                    <Button onClick={onClose}>Done</Button>
                </DialogFooter>
            </DialogContent>
        </Dialog>
    )
}

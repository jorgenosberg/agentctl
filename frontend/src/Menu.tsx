import type {LucideIcon} from 'lucide-react'
import {Fragment} from 'react'
import {ContextMenuItem, ContextMenuSeparator} from '@/components/ui/context-menu'
import {DropdownMenuItem, DropdownMenuSeparator} from '@/components/ui/dropdown-menu'

export type MenuItem = {
    label: string
    icon: LucideIcon
    onClick: () => void
    danger?: boolean
    title?: string
}

// The same items render in the ⋯ dropdown and the right-click menu; a separator goes before danger items.
export function MenuItems({items, kind}: {items: MenuItem[]; kind: 'dropdown' | 'context'}) {
    const [Item, Separator] =
        kind === 'dropdown'
            ? ([DropdownMenuItem, DropdownMenuSeparator] as const)
            : ([ContextMenuItem, ContextMenuSeparator] as const)
    return items.map(({label, icon: Icon, onClick, danger, title}, i) => (
        <Fragment key={label}>
            {danger && i > 0 && <Separator />}
            <Item variant={danger ? 'destructive' : 'default'} title={title} onSelect={onClick}>
                <Icon />
                {label}
            </Item>
        </Fragment>
    ))
}

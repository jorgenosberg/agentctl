export {cn} from 'cn'

// Without the "RuntimeError: " that String() puts before errors from Go.
export const errorText = (e: unknown) => (e instanceof Error ? e.message : String(e))

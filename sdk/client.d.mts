export function viewer(): Promise<{
  identity: 'anonymous' | 'tailscale' | 'share'
  hasInvitation: boolean
  roles: string[]
}>
export function api<T = unknown>(route: string, body?: unknown): Promise<T>

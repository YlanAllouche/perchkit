export interface App {
  slug: string
  version: string
  access: string
  url: string
  function: string
  updatedAt: number
  expiresAt: number
}
export interface RecordEvent {
  id: string
  slug: string
  version: string
  kind: string
  actor: string
  device: string
  deviceId: string
  os: string
  browser: string
  shareId: string
  method: string
  route: string
  status: number
  at: number
  durationMs: number
  bytes: number
}
export interface Grant {
  id: string
  label: string
  recipient: string
  maxUses: number
  uses: number
  expiresAt: number
  createdAt: number
  revoked: boolean
}

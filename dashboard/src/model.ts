export interface App {
  slug: string
  ownerId?: string
  warning?: string
  paused?: boolean
  suspended?: boolean
  version: string
  releaseNumber?: number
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
  releaseNumber?: number
  kind: string
  actor: string
  device: string
  deviceId: string
  os: string
  browser: string
  shareId: string
  shareLabel?: string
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
  displayName?: string
  recipient: string
  maxUses: number
  uses: number
  expiresAt: number
  createdAt: number
  revoked: boolean
}

export interface User {
  id: string
  login: string
  displayName: string
  profilePicUrl: string
  admin: boolean
  canCreate: boolean
  disabled: boolean
}

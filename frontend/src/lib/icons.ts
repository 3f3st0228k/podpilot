import { Box, Layers, Database, Copy, Boxes, Play, CalendarClock, Network, Globe, Share2, Shield, FileText, Lock, Gauge, Activity, HardDrive, Archive, UserCog, KeyRound, Link2, Server, Folder, Bell, Puzzle } from '@lucide/svelte'

const M: Record<string, any> = {
  pods: Box, deployments: Layers, statefulsets: Database, daemonsets: Copy, replicasets: Boxes, jobs: Play, cronjobs: CalendarClock,
  services: Network, ingresses: Globe, endpoints: Share2, endpointslices: Share2, networkpolicies: Shield,
  configmaps: FileText, secrets: Lock, resourcequotas: Gauge, horizontalpodautoscalers: Activity,
  persistentvolumeclaims: HardDrive, persistentvolumes: HardDrive, storageclasses: Archive,
  serviceaccounts: UserCog, roles: KeyRound, clusterroles: KeyRound, rolebindings: Link2, clusterrolebindings: Link2,
  nodes: Server, namespaces: Folder, events: Bell,
}
export const iconFor = (resource: string) => M[resource] ?? Puzzle

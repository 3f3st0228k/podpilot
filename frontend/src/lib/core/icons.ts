// Resource icons drawn for PodPilot: 24x24 grid, 1.6 stroke, round caps, no fills, one idea per icon.
// Unknown kinds (CRDs) fall back to a plain rounded square with a dot.

const hdd = '<rect x="3" y="14" width="18" height="6" rx="2"/><path d="M3.5 14 6 5.5h12L20.5 14"/><path d="M7 17h.01M11 17h.01"/>'
const shield = '<path d="M12 3 5 6v6c0 4.2 2.8 7.2 7 9 4.2-1.8 7-4.8 7-9V6z"/>'
const sync = '<path d="M5 12a7 7 0 0 1 12-5l2 2M19 12a7 7 0 0 1-12 5l-2-2"/><path d="M19 4v5h-5M5 20v-5h5"/>'

const SVG: Record<string, string> = {
  // a pod is a hexagon holding its containers
  pods: '<path d="M12 3 19.8 7.5v9L12 21l-7.8-4.5v-9z"/><circle cx="9.7" cy="12" r="1.7"/><circle cx="14.3" cy="12" r="1.7"/>',
  // replicas stacked behind each other
  deployments: '<rect x="3.5" y="3.5" width="12" height="12" rx="2.5"/><path d="M8.5 20.5h9a3 3 0 0 0 3-3v-9"/>',
  replicasets: '<rect x="3.5" y="3.5" width="11" height="11" rx="2.5"/><rect x="9.5" y="9.5" width="11" height="11" rx="2.5"/>',
  statefulsets: '<ellipse cx="12" cy="6" rx="7.5" ry="3"/><path d="M4.5 6v6c0 1.7 3.4 3 7.5 3s7.5-1.3 7.5-3V6M4.5 12v6c0 1.7 3.4 3 7.5 3s7.5-1.3 7.5-3v-6"/>',
  // one copy per node
  daemonsets: '<rect x="3.5" y="3.5" width="7" height="7" rx="2"/><rect x="13.5" y="3.5" width="7" height="7" rx="2"/><rect x="3.5" y="13.5" width="7" height="7" rx="2"/><rect x="13.5" y="13.5" width="7" height="7" rx="2"/>',
  jobs: '<rect x="3.5" y="4.5" width="17" height="15" rx="3"/><path d="m8.5 12 2.5 2.5 4.5-5"/>',
  cronjobs: '<circle cx="12" cy="12" r="8.5"/><path d="M12 7.5V12l3 2"/><path d="M12 1.5v2M22.5 12h-2"/>',
  // a gate between two endpoints
  services: '<circle cx="4.5" cy="12" r="1.8"/><circle cx="19.5" cy="12" r="1.8"/><rect x="8.5" y="7.5" width="7" height="9" rx="2"/><path d="M6.3 12h2.2M15.5 12h2.2"/>',
  ingresses: '<path d="M14 4h4.5A1.5 1.5 0 0 1 20 5.5v13a1.5 1.5 0 0 1-1.5 1.5H14"/><path d="M3.5 12H15M11 8l4 4-4 4"/>',
  endpoints: '<circle cx="5" cy="12" r="2"/><circle cx="19" cy="6" r="2"/><circle cx="19" cy="18" r="2"/><path d="m7 11.2 10-4.4M7 12.8l10 4.4"/>',
  endpointslices: '<circle cx="5" cy="12" r="2"/><circle cx="19" cy="6" r="2"/><circle cx="19" cy="18" r="2"/><path d="m7 11.2 10-4.4M7 12.8l10 4.4"/>',
  networkpolicies: shield + '<path d="M8.5 12h7"/>',
  configmaps: '<path d="M6 3.5h8l4 4v12a1.5 1.5 0 0 1-1.5 1.5h-10A1.5 1.5 0 0 1 5 19.5v-14A2 2 0 0 1 6 3.5z"/><path d="M14 3.5v4h4M8.5 12h7M8.5 16h4.5"/>',
  secrets: '<rect x="4.5" y="10.5" width="15" height="10" rx="2.5"/><path d="M8 10.5V8a4 4 0 0 1 8 0v2.5"/><circle cx="12" cy="15.5" r="1.2"/>',
  persistentvolumeclaims: hdd + '<circle cx="19" cy="5" r="2.2"/>',
  persistentvolumes: hdd,
  storageclasses: '<path d="m12 3.5 8.5 4.5-8.5 4.5L3.5 8z"/><path d="m3.5 12 8.5 4.5 8.5-4.5M3.5 16l8.5 4.5 8.5-4.5"/>',
  nodes: '<rect x="3.5" y="4" width="17" height="6.5" rx="2"/><rect x="3.5" y="13.5" width="17" height="6.5" rx="2"/><path d="M7 7.25h.01M7 16.75h.01M11 7.25h.01M11 16.75h.01"/>',
  // namespaces are boundaries: dashed
  namespaces: '<rect x="3.5" y="3.5" width="17" height="17" rx="3.5" stroke-dasharray="3.2 3"/><rect x="9" y="9" width="6" height="6" rx="1.5"/>',
  events: '<path d="M3 12h4l3-7 4 14 3-7h4"/>',
  serviceaccounts: '<circle cx="12" cy="8" r="3.5"/><path d="M5 20c.6-3.6 3.4-5.5 7-5.5s6.4 1.9 7 5.5"/>',
  roles: shield + '<path d="m9 12 2.2 2.2L15.5 10"/>',
  clusterroles: shield + '<path d="m9 12 2.2 2.2L15.5 10"/>',
  rolebindings: shield + '<path d="M9.5 10.5h5M9.5 13.5h5"/>',
  clusterrolebindings: shield + '<path d="M9.5 10.5h5M9.5 13.5h5"/>',
  horizontalpodautoscalers: '<path d="M12 3v18M8 7l4-4 4 4M8 17l4 4 4-4"/>',
  resourcequotas: '<path d="M4 17a8 8 0 1 1 16 0"/><path d="M12 17l4-5.5"/><circle cx="12" cy="17" r="1"/>',
  limitranges: '<path d="M4 17a8 8 0 1 1 16 0"/><path d="M12 17l4-5.5"/><circle cx="12" cy="17" r="1"/>',
  poddisruptionbudgets: '<path d="M12 3 19.8 7.5v9L12 21l-7.8-4.5v-9z"/><path d="M9 12h6"/>',
  leases: sync,
  customresourcedefinitions: '<path d="M9 3.5h6v4h4v6h-4v-2a2 2 0 0 0-4 0v2H5v-6h4z"/><path d="M5 13.5v7h14v-7"/>',
}
const FALLBACK = '<rect x="4" y="4" width="16" height="16" rx="4"/><circle cx="12" cy="12" r="1.6"/>'

export const iconSvg = (resource: string) => SVG[resource] ?? FALLBACK
export const iconNames = Object.keys(SVG)

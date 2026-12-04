export namespace app {
	
	export class AppInfo {
	    version: string;
	    author: string;
	    repo: string;
	    go: string;
	    client: string;
	    os: string;
	    config: string;
	
	    static createFrom(source: any = {}) {
	        return new AppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.author = source["author"];
	        this.repo = source["repo"];
	        this.go = source["go"];
	        this.client = source["client"];
	        this.os = source["os"];
	        this.config = source["config"];
	    }
	}
	export class CanIResult {
	    allowed: boolean;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new CanIResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.allowed = source["allowed"];
	        this.reason = source["reason"];
	    }
	}
	export class Change {
	    id: string;
	    time: number;
	    cluster: string;
	    action: string;
	    ref: string;
	    namespace: string;
	    name: string;
	    before: string;
	    after: string;
	    undone: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Change(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.time = source["time"];
	        this.cluster = source["cluster"];
	        this.action = source["action"];
	        this.ref = source["ref"];
	        this.namespace = source["namespace"];
	        this.name = source["name"];
	        this.before = source["before"];
	        this.after = source["after"];
	        this.undone = source["undone"];
	    }
	}
	export class Kind {
	    ref: string;
	    group: string;
	    resource: string;
	    kind: string;
	    namespaced: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Kind(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ref = source["ref"];
	        this.group = source["group"];
	        this.resource = source["resource"];
	        this.kind = source["kind"];
	        this.namespaced = source["namespaced"];
	    }
	}
	export class ClusterInfo {
	    version: string;
	    kinds: Kind[];
	
	    static createFrom(source: any = {}) {
	        return new ClusterInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.kinds = this.convertValues(source["kinds"], Kind);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CustomRow {
	    namespace: string;
	    name: string;
	    cells: string[];
	
	    static createFrom(source: any = {}) {
	        return new CustomRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.namespace = source["namespace"];
	        this.name = source["name"];
	        this.cells = source["cells"];
	    }
	}
	export class ViewColumn {
	    title: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new ViewColumn(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.path = source["path"];
	    }
	}
	export class CustomView {
	    name: string;
	    ref: string;
	    columns: ViewColumn[];
	
	    static createFrom(source: any = {}) {
	        return new CustomView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.ref = source["ref"];
	        this.columns = this.convertValues(source["columns"], ViewColumn);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Finding {
	    severity: string;
	    title: string;
	    detail: string;
	    fix: string;
	
	    static createFrom(source: any = {}) {
	        return new Finding(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.severity = source["severity"];
	        this.title = source["title"];
	        this.detail = source["detail"];
	        this.fix = source["fix"];
	    }
	}
	export class DiagResult {
	    pod: string;
	    status: string;
	    findings: Finding[];
	
	    static createFrom(source: any = {}) {
	        return new DiagResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pod = source["pod"];
	        this.status = source["status"];
	        this.findings = this.convertValues(source["findings"], Finding);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DiffPair {
	    before: string;
	    after: string;
	
	    static createFrom(source: any = {}) {
	        return new DiffPair(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.before = source["before"];
	        this.after = source["after"];
	    }
	}
	export class EventInfo {
	    type: string;
	    reason: string;
	    message: string;
	    object: string;
	    count: number;
	    time: number;
	    namespace: string;
	
	    static createFrom(source: any = {}) {
	        return new EventInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.reason = source["reason"];
	        this.message = source["message"];
	        this.object = source["object"];
	        this.count = source["count"];
	        this.time = source["time"];
	        this.namespace = source["namespace"];
	    }
	}
	
	export class FleetPod {
	    cluster: string;
	    namespace: string;
	    name: string;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new FleetPod(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cluster = source["cluster"];
	        this.namespace = source["namespace"];
	        this.name = source["name"];
	        this.status = source["status"];
	    }
	}
	export class FleetCluster {
	    name: string;
	    version: string;
	    error: string;
	    nodes: number;
	    nodesReady: number;
	    pods: number;
	    podsBad: number;
	    warnings: number;
	    problems: FleetPod[];
	
	    static createFrom(source: any = {}) {
	        return new FleetCluster(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.version = source["version"];
	        this.error = source["error"];
	        this.nodes = source["nodes"];
	        this.nodesReady = source["nodesReady"];
	        this.pods = source["pods"];
	        this.podsBad = source["podsBad"];
	        this.warnings = source["warnings"];
	        this.problems = this.convertValues(source["problems"], FleetPod);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ForwardInfo {
	    id: string;
	    cluster: string;
	    namespace: string;
	    target: string;
	    pod: string;
	    local: number;
	    remote: number;
	
	    static createFrom(source: any = {}) {
	        return new ForwardInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.cluster = source["cluster"];
	        this.namespace = source["namespace"];
	        this.target = source["target"];
	        this.pod = source["pod"];
	        this.local = source["local"];
	        this.remote = source["remote"];
	    }
	}
	export class GEdge {
	    from: string;
	    to: string;
	    type: string;
	
	    static createFrom(source: any = {}) {
	        return new GEdge(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.to = source["to"];
	        this.type = source["type"];
	    }
	}
	export class GNode {
	    id: string;
	    kind: string;
	    name: string;
	    namespace: string;
	    status: string;
	    detail: string;
	    issue: string;
	
	    static createFrom(source: any = {}) {
	        return new GNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.namespace = source["namespace"];
	        this.status = source["status"];
	        this.detail = source["detail"];
	        this.issue = source["issue"];
	    }
	}
	export class GitOpsItem {
	    system: string;
	    kind: string;
	    ref: string;
	    namespace: string;
	    name: string;
	    sync: string;
	    health: string;
	    revision: string;
	    source: string;
	    message: string;
	    suspended: boolean;
	
	    static createFrom(source: any = {}) {
	        return new GitOpsItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.system = source["system"];
	        this.kind = source["kind"];
	        this.ref = source["ref"];
	        this.namespace = source["namespace"];
	        this.name = source["name"];
	        this.sync = source["sync"];
	        this.health = source["health"];
	        this.revision = source["revision"];
	        this.source = source["source"];
	        this.message = source["message"];
	        this.suspended = source["suspended"];
	    }
	}
	export class Graph {
	    nodes: GNode[];
	    edges: GEdge[];
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Graph(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.nodes = this.convertValues(source["nodes"], GNode);
	        this.edges = this.convertValues(source["edges"], GEdge);
	        this.truncated = source["truncated"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class HelmRevision {
	    revision: number;
	    status: string;
	    updated: number;
	    chart: string;
	
	    static createFrom(source: any = {}) {
	        return new HelmRevision(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.revision = source["revision"];
	        this.status = source["status"];
	        this.updated = source["updated"];
	        this.chart = source["chart"];
	    }
	}
	export class HelmDetail {
	    name: string;
	    namespace: string;
	    chart: string;
	    chartVersion: string;
	    appVersion: string;
	    status: string;
	    revision: number;
	    updated: number;
	    values: string;
	    manifest: string;
	    notes: string;
	    history: HelmRevision[];
	
	    static createFrom(source: any = {}) {
	        return new HelmDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.namespace = source["namespace"];
	        this.chart = source["chart"];
	        this.chartVersion = source["chartVersion"];
	        this.appVersion = source["appVersion"];
	        this.status = source["status"];
	        this.revision = source["revision"];
	        this.updated = source["updated"];
	        this.values = source["values"];
	        this.manifest = source["manifest"];
	        this.notes = source["notes"];
	        this.history = this.convertValues(source["history"], HelmRevision);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class HelmRelease {
	    name: string;
	    namespace: string;
	    chart: string;
	    chartVersion: string;
	    appVersion: string;
	    status: string;
	    revision: number;
	    updated: number;
	
	    static createFrom(source: any = {}) {
	        return new HelmRelease(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.namespace = source["namespace"];
	        this.chart = source["chart"];
	        this.chartVersion = source["chartVersion"];
	        this.appVersion = source["appVersion"];
	        this.status = source["status"];
	        this.revision = source["revision"];
	        this.updated = source["updated"];
	    }
	}
	
	export class Hit {
	    cluster: string;
	    ref: string;
	    kind: string;
	    namespace: string;
	    name: string;
	    info: string;
	
	    static createFrom(source: any = {}) {
	        return new Hit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cluster = source["cluster"];
	        this.ref = source["ref"];
	        this.kind = source["kind"];
	        this.namespace = source["namespace"];
	        this.name = source["name"];
	        this.info = source["info"];
	    }
	}
	export class Issue {
	    severity: string;
	    rule: string;
	    kind: string;
	    namespace: string;
	    name: string;
	    container: string;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new Issue(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.severity = source["severity"];
	        this.rule = source["rule"];
	        this.kind = source["kind"];
	        this.namespace = source["namespace"];
	        this.name = source["name"];
	        this.container = source["container"];
	        this.detail = source["detail"];
	    }
	}
	
	export class TopPod {
	    namespace: string;
	    name: string;
	    cpu: number;
	    mem: number;
	
	    static createFrom(source: any = {}) {
	        return new TopPod(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.namespace = source["namespace"];
	        this.name = source["name"];
	        this.cpu = source["cpu"];
	        this.mem = source["mem"];
	    }
	}
	export class MetricsSnapshot {
	    available: boolean;
	    nodes: Record<string, Array<Point>>;
	    topCpu: TopPod[];
	    topMem: TopPod[];
	
	    static createFrom(source: any = {}) {
	        return new MetricsSnapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.nodes = this.convertValues(source["nodes"], Array<Point>, true);
	        this.topCpu = this.convertValues(source["topCpu"], TopPod);
	        this.topMem = this.convertValues(source["topMem"], TopPod);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class NodeInfo {
	    name: string;
	    ready: boolean;
	    roles: string;
	    version: string;
	    cpuAlloc: number;
	    memAlloc: number;
	    cpuUse: number;
	    memUse: number;
	
	    static createFrom(source: any = {}) {
	        return new NodeInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.ready = source["ready"];
	        this.roles = source["roles"];
	        this.version = source["version"];
	        this.cpuAlloc = source["cpuAlloc"];
	        this.memAlloc = source["memAlloc"];
	        this.cpuUse = source["cpuUse"];
	        this.memUse = source["memUse"];
	    }
	}
	export class NodeRes {
	    name: string;
	    capCpu: number;
	    capMem: number;
	    capPods: number;
	    allocCpu: number;
	    allocMem: number;
	    allocPods: number;
	    reqCpu: number;
	    reqMem: number;
	    limCpu: number;
	    limMem: number;
	    pods: number;
	    useCpu: number;
	    useMem: number;
	
	    static createFrom(source: any = {}) {
	        return new NodeRes(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.capCpu = source["capCpu"];
	        this.capMem = source["capMem"];
	        this.capPods = source["capPods"];
	        this.allocCpu = source["allocCpu"];
	        this.allocMem = source["allocMem"];
	        this.allocPods = source["allocPods"];
	        this.reqCpu = source["reqCpu"];
	        this.reqMem = source["reqMem"];
	        this.limCpu = source["limCpu"];
	        this.limMem = source["limMem"];
	        this.pods = source["pods"];
	        this.useCpu = source["useCpu"];
	        this.useMem = source["useMem"];
	    }
	}
	export class ObjectData {
	    yaml: string;
	    json: string;
	
	    static createFrom(source: any = {}) {
	        return new ObjectData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.yaml = source["yaml"];
	        this.json = source["json"];
	    }
	}
	export class OvPod {
	    namespace: string;
	    name: string;
	    status: string;
	    node: string;
	
	    static createFrom(source: any = {}) {
	        return new OvPod(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.namespace = source["namespace"];
	        this.name = source["name"];
	        this.status = source["status"];
	        this.node = source["node"];
	    }
	}
	export class Overview {
	    nodes: NodeInfo[];
	    pods: Record<string, number>;
	    podList: OvPod[];
	    namespaces: number;
	    warnings: EventInfo[];
	    deployments: number;
	    services: number;
	
	    static createFrom(source: any = {}) {
	        return new Overview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.nodes = this.convertValues(source["nodes"], NodeInfo);
	        this.pods = source["pods"];
	        this.podList = this.convertValues(source["podList"], OvPod);
	        this.namespaces = source["namespaces"];
	        this.warnings = this.convertValues(source["warnings"], EventInfo);
	        this.deployments = source["deployments"];
	        this.services = source["services"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PVCInfo {
	    namespace: string;
	    name: string;
	    status: string;
	    class: string;
	    capacity: number;
	    used: number;
	    pod: string;
	
	    static createFrom(source: any = {}) {
	        return new PVCInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.namespace = source["namespace"];
	        this.name = source["name"];
	        this.status = source["status"];
	        this.class = source["class"];
	        this.capacity = source["capacity"];
	        this.used = source["used"];
	        this.pod = source["pod"];
	    }
	}
	export class PodBrief {
	    name: string;
	    status: string;
	    ready: string;
	    restarts: number;
	    node: string;
	    created: number;
	
	    static createFrom(source: any = {}) {
	        return new PodBrief(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.status = source["status"];
	        this.ready = source["ready"];
	        this.restarts = source["restarts"];
	        this.node = source["node"];
	        this.created = source["created"];
	    }
	}
	export class Point {
	    t: number;
	    cpu: number;
	    mem: number;
	
	    static createFrom(source: any = {}) {
	        return new Point(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.t = source["t"];
	        this.cpu = source["cpu"];
	        this.mem = source["mem"];
	    }
	}
	export class Revision {
	    revision: number;
	    name: string;
	    images: string[];
	    created: number;
	    replicas: number;
	    cause: string;
	    current: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Revision(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.revision = source["revision"];
	        this.name = source["name"];
	        this.images = source["images"];
	        this.created = source["created"];
	        this.replicas = source["replicas"];
	        this.cause = source["cause"];
	        this.current = source["current"];
	    }
	}
	export class RuleInfo {
	    verbs: string[];
	    groups: string[];
	    resources: string[];
	    names: string[];
	    urls: string[];
	
	    static createFrom(source: any = {}) {
	        return new RuleInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.verbs = source["verbs"];
	        this.groups = source["groups"];
	        this.resources = source["resources"];
	        this.names = source["names"];
	        this.urls = source["urls"];
	    }
	}
	export class SavedForwardState {
	    id: string;
	    cluster: string;
	    namespace: string;
	    kind: string;
	    name: string;
	    local: number;
	    remote: number;
	    active: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SavedForwardState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.cluster = source["cluster"];
	        this.namespace = source["namespace"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.local = source["local"];
	        this.remote = source["remote"];
	        this.active = source["active"];
	    }
	}
	export class Vuln {
	    ID: string;
	    Pkg: string;
	    Installed: string;
	    Fixed: string;
	    Severity: string;
	    Title: string;
	
	    static createFrom(source: any = {}) {
	        return new Vuln(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ID = source["ID"];
	        this.Pkg = source["Pkg"];
	        this.Installed = source["Installed"];
	        this.Fixed = source["Fixed"];
	        this.Severity = source["Severity"];
	        this.Title = source["Title"];
	    }
	}
	export class ScanResult {
	    image: string;
	    critical: number;
	    high: number;
	    top: Vuln[];
	
	    static createFrom(source: any = {}) {
	        return new ScanResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.image = source["image"];
	        this.critical = source["critical"];
	        this.high = source["high"];
	        this.top = this.convertValues(source["top"], Vuln);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ShellInfo {
	    id: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new ShellInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	    }
	}
	export class Sizing {
	    kind: string;
	    ref: string;
	    namespace: string;
	    name: string;
	    pods: number;
	    reqCpu: number;
	    reqMem: number;
	    peakCpu: number;
	    peakMem: number;
	    sugCpu: number;
	    sugMem: number;
	    noRequests: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Sizing(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.ref = source["ref"];
	        this.namespace = source["namespace"];
	        this.name = source["name"];
	        this.pods = source["pods"];
	        this.reqCpu = source["reqCpu"];
	        this.reqMem = source["reqMem"];
	        this.peakCpu = source["peakCpu"];
	        this.peakMem = source["peakMem"];
	        this.sugCpu = source["sugCpu"];
	        this.sugMem = source["sugMem"];
	        this.noRequests = source["noRequests"];
	    }
	}
	
	export class Unused {
	    kind: string;
	    ref: string;
	    namespace: string;
	    name: string;
	    age: number;
	    why: string;
	
	    static createFrom(source: any = {}) {
	        return new Unused(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.ref = source["ref"];
	        this.namespace = source["namespace"];
	        this.name = source["name"];
	        this.age = source["age"];
	        this.why = source["why"];
	    }
	}
	export class UpdateInfo {
	    latest: string;
	    url: string;
	    newer: boolean;
	
	    static createFrom(source: any = {}) {
	        return new UpdateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.latest = source["latest"];
	        this.url = source["url"];
	        this.newer = source["newer"];
	    }
	}
	

}


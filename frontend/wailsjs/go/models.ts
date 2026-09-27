export namespace agentsbx {
	
	export class Spec {
	    profile: string;
	    agent: string;
	    repo: string;
	    workspace: string;
	    branch: string;
	
	    static createFrom(source: any = {}) {
	        return new Spec(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profile = source["profile"];
	        this.agent = source["agent"];
	        this.repo = source["repo"];
	        this.workspace = source["workspace"];
	        this.branch = source["branch"];
	    }
	}
	export class Workspace {
	    name: string;
	    status: string;
	    profile: string;
	    agent: string;
	    repo: string;
	    workspace: string;
	    branch: string;
	    managed: boolean;
	    cpus: number;
	    memory: string;
	    created_at: string;
	    last_used_at: string;
	
	    static createFrom(source: any = {}) {
	        return new Workspace(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.status = source["status"];
	        this.profile = source["profile"];
	        this.agent = source["agent"];
	        this.repo = source["repo"];
	        this.workspace = source["workspace"];
	        this.branch = source["branch"];
	        this.managed = source["managed"];
	        this.cpus = source["cpus"];
	        this.memory = source["memory"];
	        this.created_at = source["created_at"];
	        this.last_used_at = source["last_used_at"];
	    }
	}

}

export namespace main {
	
	export class Terminal {
	    id: string;
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new Terminal(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.url = source["url"];
	    }
	}
	export class Creation {
	    sandbox: string;
	    terminal: Terminal;
	
	    static createFrom(source: any = {}) {
	        return new Creation(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sandbox = source["sandbox"];
	        this.terminal = this.convertValues(source["terminal"], Terminal);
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
	
	export class WorkspaceOptions {
	    profiles: string[];
	    agents: string[];
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profiles = source["profiles"];
	        this.agents = source["agents"];
	    }
	}

}


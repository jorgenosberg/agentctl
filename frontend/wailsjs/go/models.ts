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

export namespace sbx {
	
	export class Sandbox {
	    name: string;
	    id: string;
	    agent: string;
	    status: string;
	    cpus: number;
	    memory: string;
	    last_used_at: string;
	    created_at: string;
	
	    static createFrom(source: any = {}) {
	        return new Sandbox(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.id = source["id"];
	        this.agent = source["agent"];
	        this.status = source["status"];
	        this.cpus = source["cpus"];
	        this.memory = source["memory"];
	        this.last_used_at = source["last_used_at"];
	        this.created_at = source["created_at"];
	    }
	}

}


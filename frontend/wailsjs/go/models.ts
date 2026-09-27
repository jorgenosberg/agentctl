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


export namespace main {
	
	export class RenderConfig {
	    width: number;
	    height: number;
	    samplesPerPixel: number;
	    maxDepth: number;
	    scene: string;
	    tileSize: number;
	
	    static createFrom(source: any = {}) {
	        return new RenderConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.width = source["width"];
	        this.height = source["height"];
	        this.samplesPerPixel = source["samplesPerPixel"];
	        this.maxDepth = source["maxDepth"];
	        this.scene = source["scene"];
	        this.tileSize = source["tileSize"];
	    }
	}
	export class RenderInfo {
	    width: number;
	    height: number;
	    totalTiles: number;
	
	    static createFrom(source: any = {}) {
	        return new RenderInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.width = source["width"];
	        this.height = source["height"];
	        this.totalTiles = source["totalTiles"];
	    }
	}

}


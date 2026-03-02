export namespace main {
	
	export class CameraConfig {
	    from: number[];
	    at: number[];
	    fov: number;
	
	    static createFrom(source: any = {}) {
	        return new CameraConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.at = source["at"];
	        this.fov = source["fov"];
	    }
	}
	export class MaterialConfig {
	    type: string;
	    color: number[];
	    fuzz: number;
	    refIdx: number;
	    intensity: number;
	
	    static createFrom(source: any = {}) {
	        return new MaterialConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.color = source["color"];
	        this.fuzz = source["fuzz"];
	        this.refIdx = source["refIdx"];
	        this.intensity = source["intensity"];
	    }
	}
	export class SceneObjectDef {
	    id: string;
	    type: string;
	    name: string;
	    position: number[];
	    rotation: number[];
	    scale: number[];
	    radius: number;
	    size: number[];
	    vertices: number[][];
	    smoothShading: boolean;
	    material: MaterialConfig;
	
	    static createFrom(source: any = {}) {
	        return new SceneObjectDef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.type = source["type"];
	        this.name = source["name"];
	        this.position = source["position"];
	        this.rotation = source["rotation"];
	        this.scale = source["scale"];
	        this.radius = source["radius"];
	        this.size = source["size"];
	        this.vertices = source["vertices"];
	        this.smoothShading = source["smoothShading"];
	        this.material = this.convertValues(source["material"], MaterialConfig);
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
	export class PresetResult {
	    objects: SceneObjectDef[];
	    environment: string;
	    camera: CameraConfig;
	
	    static createFrom(source: any = {}) {
	        return new PresetResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.objects = this.convertValues(source["objects"], SceneObjectDef);
	        this.environment = source["environment"];
	        this.camera = this.convertValues(source["camera"], CameraConfig);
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
	export class RenderConfig {
	    width: number;
	    height: number;
	    samplesPerPixel: number;
	    maxDepth: number;
	    tileSize: number;
	    camera: CameraConfig;
	
	    static createFrom(source: any = {}) {
	        return new RenderConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.width = source["width"];
	        this.height = source["height"];
	        this.samplesPerPixel = source["samplesPerPixel"];
	        this.maxDepth = source["maxDepth"];
	        this.tileSize = source["tileSize"];
	        this.camera = this.convertValues(source["camera"], CameraConfig);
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
	export class RenderInfo {
	    width: number;
	    height: number;
	    totalTiles: number;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new RenderInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.width = source["width"];
	        this.height = source["height"];
	        this.totalTiles = source["totalTiles"];
	        this.error = source["error"];
	    }
	}

}


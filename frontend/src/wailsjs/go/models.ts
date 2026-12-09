export namespace actions {
	
	export class Option {
	    value: string;
	    label: string;
	    os?: string;
	
	    static createFrom(source: any = {}) {
	        return new Option(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.value = source["value"];
	        this.label = source["label"];
	        this.os = source["os"];
	    }
	}
	export class Field {
	    key: string;
	    label: string;
	    type: string;
	    required: boolean;
	    placeholder?: string;
	    help?: string;
	    options?: Option[];
	    default?: any;
	    min?: number;
	    max?: number;
	    os?: string;
	
	    static createFrom(source: any = {}) {
	        return new Field(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.label = source["label"];
	        this.type = source["type"];
	        this.required = source["required"];
	        this.placeholder = source["placeholder"];
	        this.help = source["help"];
	        this.options = this.convertValues(source["options"], Option);
	        this.default = source["default"];
	        this.min = source["min"];
	        this.max = source["max"];
	        this.os = source["os"];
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
	export class Meta {
	    type: string;
	    name: string;
	    description: string;
	    category: string;
	    icon: string;
	    fields: Field[];
	    dangerous: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Meta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.category = source["category"];
	        this.icon = source["icon"];
	        this.fields = this.convertValues(source["fields"], Field);
	        this.dangerous = source["dangerous"];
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
	
	export class Preset {
	    id: string;
	    name: string;
	    description: string;
	    category: string;
	    icon: string;
	    color: string;
	    steps: storage.ActionInstance[];
	    needsSetup: boolean;
	    os?: string;
	
	    static createFrom(source: any = {}) {
	        return new Preset(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.category = source["category"];
	        this.icon = source["icon"];
	        this.color = source["color"];
	        this.steps = this.convertValues(source["steps"], storage.ActionInstance);
	        this.needsSetup = source["needsSetup"];
	        this.os = source["os"];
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
	export class Result {
	    status: string;
	    message: string;
	    output?: string;
	    durationMs: number;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.message = source["message"];
	        this.output = source["output"];
	        this.durationMs = source["durationMs"];
	    }
	}

}

export namespace main {
	
	export class AppState {
	    config?: storage.Config;
	    numLock: boolean;
	    shortcutActive: boolean;
	    bypassUntil: number;
	    hookInstalled: boolean;
	    nativeError: string;
	    hotkeyErrors: Record<string, string>;
	    loadWarning: string;
	    startupEnabled: boolean;
	    needsPermission: boolean;
	    platform: string;
	    version: string;
	    running: Record<string, string>;
	    dataDir: string;
	
	    static createFrom(source: any = {}) {
	        return new AppState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.config = this.convertValues(source["config"], storage.Config);
	        this.numLock = source["numLock"];
	        this.shortcutActive = source["shortcutActive"];
	        this.bypassUntil = source["bypassUntil"];
	        this.hookInstalled = source["hookInstalled"];
	        this.nativeError = source["nativeError"];
	        this.hotkeyErrors = source["hotkeyErrors"];
	        this.loadWarning = source["loadWarning"];
	        this.startupEnabled = source["startupEnabled"];
	        this.needsPermission = source["needsPermission"];
	        this.platform = source["platform"];
	        this.version = source["version"];
	        this.running = source["running"];
	        this.dataDir = source["dataDir"];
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
	export class Diagnostics {
	    version: string;
	    goVersion: string;
	    os: string;
	    osBuild: number;
	    webView2: string;
	    supportedOs: string;
	    license: string;
	    dataDir: string;
	    logFile: string;
	    hookInstalled: boolean;
	    droppedKeys: number;
	    goroutines: number;
	    heapMB: string;
	    actionTypes: number;
	    nativeError: string;
	
	    static createFrom(source: any = {}) {
	        return new Diagnostics(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.goVersion = source["goVersion"];
	        this.os = source["os"];
	        this.osBuild = source["osBuild"];
	        this.webView2 = source["webView2"];
	        this.supportedOs = source["supportedOs"];
	        this.license = source["license"];
	        this.dataDir = source["dataDir"];
	        this.logFile = source["logFile"];
	        this.hookInstalled = source["hookInstalled"];
	        this.droppedKeys = source["droppedKeys"];
	        this.goroutines = source["goroutines"];
	        this.heapMB = source["heapMB"];
	        this.actionTypes = source["actionTypes"];
	        this.nativeError = source["nativeError"];
	    }
	}

}

export namespace overlay {
	
	export class MonitorInfo {
	    index: number;
	    label: string;
	    primary: boolean;
	
	    static createFrom(source: any = {}) {
	        return new MonitorInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.label = source["label"];
	        this.primary = source["primary"];
	    }
	}

}

export namespace platform {
	
	export class App {
	    name: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new App(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	    }
	}

}

export namespace profiles {
	
	export class ImportReport {
	    imported: string[];
	    needsReview: number;
	    errors: string[];
	
	    static createFrom(source: any = {}) {
	        return new ImportReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.imported = source["imported"];
	        this.needsReview = source["needsReview"];
	        this.errors = source["errors"];
	    }
	}
	export class Template {
	    id: string;
	    name: string;
	    description: string;
	    keys: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new Template(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.keys = source["keys"];
	    }
	}

}

export namespace storage {
	
	export class ActionInstance {
	    id: string;
	    type: string;
	    name: string;
	    config: Record<string, any>;
	    needsReview?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ActionInstance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.type = source["type"];
	        this.name = source["name"];
	        this.config = source["config"];
	        this.needsReview = source["needsReview"];
	    }
	}
	export class OverlaySettings {
	    enabled: boolean;
	    showOnActivate: boolean;
	    durationMs: number;
	    opacity: number;
	    position: string;
	    monitor: number;
	    persistent: boolean;
	    dock: boolean;
	    dockEdge: string;
	    dockOffset: number;
	    dockMonitor: number;
	    scale: number;
	    clickThrough: boolean;
	    hideIconWithWindow: boolean;
	
	    static createFrom(source: any = {}) {
	        return new OverlaySettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.showOnActivate = source["showOnActivate"];
	        this.durationMs = source["durationMs"];
	        this.opacity = source["opacity"];
	        this.position = source["position"];
	        this.monitor = source["monitor"];
	        this.persistent = source["persistent"];
	        this.dock = source["dock"];
	        this.dockEdge = source["dockEdge"];
	        this.dockOffset = source["dockOffset"];
	        this.dockMonitor = source["dockMonitor"];
	        this.scale = source["scale"];
	        this.clickThrough = source["clickThrough"];
	        this.hideIconWithWindow = source["hideIconWithWindow"];
	    }
	}
	export class KeyboardSettings {
	    activationMode: string;
	    toggleHotkey: string;
	    bypassHotkey: string;
	    bypassSeconds: number;
	    emergencyHotkey: string;
	    overlayHotkey: string;
	    preventRepeat: boolean;
	    altTrigger: string;
	
	    static createFrom(source: any = {}) {
	        return new KeyboardSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.activationMode = source["activationMode"];
	        this.toggleHotkey = source["toggleHotkey"];
	        this.bypassHotkey = source["bypassHotkey"];
	        this.bypassSeconds = source["bypassSeconds"];
	        this.emergencyHotkey = source["emergencyHotkey"];
	        this.overlayHotkey = source["overlayHotkey"];
	        this.preventRepeat = source["preventRepeat"];
	        this.altTrigger = source["altTrigger"];
	    }
	}
	export class Settings {
	    theme: string;
	    launchOnStartup: boolean;
	    startMinimized: boolean;
	    minimizeToTray: boolean;
	    keyboard: KeyboardSettings;
	    overlay: OverlaySettings;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.theme = source["theme"];
	        this.launchOnStartup = source["launchOnStartup"];
	        this.startMinimized = source["startMinimized"];
	        this.minimizeToTray = source["minimizeToTray"];
	        this.keyboard = this.convertValues(source["keyboard"], KeyboardSettings);
	        this.overlay = this.convertValues(source["overlay"], OverlaySettings);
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
	export class KeyAssignment {
	    name: string;
	    icon: string;
	    color: string;
	    steps: ActionInstance[];
	    continueOnError: boolean;
	    timeoutSec: number;
	
	    static createFrom(source: any = {}) {
	        return new KeyAssignment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.icon = source["icon"];
	        this.color = source["color"];
	        this.steps = this.convertValues(source["steps"], ActionInstance);
	        this.continueOnError = source["continueOnError"];
	        this.timeoutSec = source["timeoutSec"];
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
	export class Profile {
	    id: string;
	    name: string;
	    hotkey: string;
	    keys: Record<string, KeyAssignment>;
	
	    static createFrom(source: any = {}) {
	        return new Profile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.hotkey = source["hotkey"];
	        this.keys = this.convertValues(source["keys"], KeyAssignment, true);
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
	export class Config {
	    schemaVersion: number;
	    profiles: Profile[];
	    activeProfileId: string;
	    shortcutsEnabled: boolean;
	    onboarded: boolean;
	    settings: Settings;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schemaVersion = source["schemaVersion"];
	        this.profiles = this.convertValues(source["profiles"], Profile);
	        this.activeProfileId = source["activeProfileId"];
	        this.shortcutsEnabled = source["shortcutsEnabled"];
	        this.onboarded = source["onboarded"];
	        this.settings = this.convertValues(source["settings"], Settings);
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
	
	
	
	

}


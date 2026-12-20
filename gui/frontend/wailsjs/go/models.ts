export namespace gui {
	
	export class ProjectInfo {
	    dir: string;
	    title: string;
	    format: string;
	    theme: string;
	    captionStyle: string;
	    beats: number;
	    duration: number;
	    hasDraft: boolean;
	    skillDir: string;
	
	    static createFrom(source: any = {}) {
	        return new ProjectInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dir = source["dir"];
	        this.title = source["title"];
	        this.format = source["format"];
	        this.theme = source["theme"];
	        this.captionStyle = source["captionStyle"];
	        this.beats = source["beats"];
	        this.duration = source["duration"];
	        this.hasDraft = source["hasDraft"];
	        this.skillDir = source["skillDir"];
	    }
	}
	export class Settings {
	    theme: string;
	    lastProject: string;
	    recent: string[];
	    saveFolder: string;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.theme = source["theme"];
	        this.lastProject = source["lastProject"];
	        this.recent = source["recent"];
	        this.saveFolder = source["saveFolder"];
	    }
	}
	export class Setup {
	    script: string;
	    beats: number;
	    narration: boolean;
	    transcribed: boolean;
	    timed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Setup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.script = source["script"];
	        this.beats = source["beats"];
	        this.narration = source["narration"];
	        this.transcribed = source["transcribed"];
	        this.timed = source["timed"];
	    }
	}
	export class ThemeInfo {
	    id: string;
	    name: string;
	    dark: boolean;
	    source?: string;
	    colors: Record<string, string>;
	    aaFailures: string[];
	
	    static createFrom(source: any = {}) {
	        return new ThemeInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.dark = source["dark"];
	        this.source = source["source"];
	        this.colors = source["colors"];
	        this.aaFailures = source["aaFailures"];
	    }
	}

}

export namespace plan {
	
	export class FormatSpec {
	    id: string;
	    name: string;
	    width: number;
	    height: number;
	    for: string;
	
	    static createFrom(source: any = {}) {
	        return new FormatSpec(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.for = source["for"];
	    }
	}

}

export namespace theme {
	
	export class CaptionStyle {
	    id: string;
	    name: string;
	    description: string;
	    fontSize: number;
	    fontWeight: number;
	    stroke: number;
	    uppercase: boolean;
	    fill: string;
	    strokeColor: string;
	    active: string;
	    activeScale: number;
	    box: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CaptionStyle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.fontSize = source["fontSize"];
	        this.fontWeight = source["fontWeight"];
	        this.stroke = source["stroke"];
	        this.uppercase = source["uppercase"];
	        this.fill = source["fill"];
	        this.strokeColor = source["strokeColor"];
	        this.active = source["active"];
	        this.activeScale = source["activeScale"];
	        this.box = source["box"];
	    }
	}

}


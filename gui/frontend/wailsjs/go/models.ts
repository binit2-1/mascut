export namespace gui {
	
	export class Decision {
	    approve: string[];
	    promote: string[];
	    saveGolden: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Decision(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.approve = source["approve"];
	        this.promote = source["promote"];
	        this.saveGolden = source["saveGolden"];
	    }
	}
	export class LessonProposal {
	    key: string;
	    text: string;
	    evidence: string[];
	    diff: string;
	
	    static createFrom(source: any = {}) {
	        return new LessonProposal(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.text = source["text"];
	        this.evidence = source["evidence"];
	        this.diff = source["diff"];
	    }
	}
	export class LessonReview {
	    changes: string[];
	    lessons: LessonProposal[];
	    promotable: learn.Entry[];
	    alreadyLearned: boolean;
	    current: learn.Entry[];
	
	    static createFrom(source: any = {}) {
	        return new LessonReview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.changes = source["changes"];
	        this.lessons = this.convertValues(source["lessons"], LessonProposal);
	        this.promotable = this.convertValues(source["promotable"], learn.Entry);
	        this.alreadyLearned = source["alreadyLearned"];
	        this.current = this.convertValues(source["current"], learn.Entry);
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
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.theme = source["theme"];
	        this.lastProject = source["lastProject"];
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

export namespace learn {
	
	export class Entry {
	    Text: string;
	    Key: string;
	    Seen: number;
	
	    static createFrom(source: any = {}) {
	        return new Entry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Text = source["Text"];
	        this.Key = source["Key"];
	        this.Seen = source["Seen"];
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


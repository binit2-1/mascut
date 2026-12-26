export namespace agent {
	
	export class Account {
	    engine: string;
	    name: string;
	    installed: boolean;
	    signedIn: boolean;
	    canSignIn: boolean;
	    plan: string;
	    note: string;
	    models: boolean;
	    full: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Account(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.engine = source["engine"];
	        this.name = source["name"];
	        this.installed = source["installed"];
	        this.signedIn = source["signedIn"];
	        this.canSignIn = source["canSignIn"];
	        this.plan = source["plan"];
	        this.note = source["note"];
	        this.models = source["models"];
	        this.full = source["full"];
	    }
	}
	export class Choice {
	    main?: string;
	    quick?: string;
	
	    static createFrom(source: any = {}) {
	        return new Choice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.main = source["main"];
	        this.quick = source["quick"];
	    }
	}
	export class ModelInfo {
	    id: string;
	    name: string;
	    pictures: boolean;
	    free: boolean;
	    efforts?: string[];
	
	    static createFrom(source: any = {}) {
	        return new ModelInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.pictures = source["pictures"];
	        this.free = source["free"];
	        this.efforts = source["efforts"];
	    }
	}

}

export namespace character {
	
	export class MoodInfo {
	    id: string;
	    name: string;
	    about: string;
	
	    static createFrom(source: any = {}) {
	        return new MoodInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.about = source["about"];
	    }
	}

}

export namespace draft {
	
	export class Decision {
	    script?: string;
	    change?: string;
	
	    static createFrom(source: any = {}) {
	        return new Decision(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.script = source["script"];
	        this.change = source["change"];
	    }
	}
	export class Mine {
	    path: string;
	    use?: string;
	    must?: boolean;
	    hidden?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Mine(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.use = source["use"];
	        this.must = source["must"];
	        this.hidden = source["hidden"];
	    }
	}
	export class need {
	    key: string;
	    show: string;
	    how: string;
	    query: string;
	    alts?: string[];
	    else?: need;
	    words?: string;
	    url?: string;
	    do?: string;
	    film?: boolean;
	    path?: string;
	    of?: string;
	    asset?: string;
	    lost?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new need(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.show = source["show"];
	        this.how = source["how"];
	        this.query = source["query"];
	        this.alts = source["alts"];
	        this.else = this.convertValues(source["else"], need);
	        this.words = source["words"];
	        this.url = source["url"];
	        this.do = source["do"];
	        this.film = source["film"];
	        this.path = source["path"];
	        this.of = source["of"];
	        this.asset = source["asset"];
	        this.lost = source["lost"];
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

export namespace gui {
	
	export class AgentChoice {
	    main?: string;
	    quick?: string;
	    nowMain: string;
	    nowQuick: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentChoice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.main = source["main"];
	        this.quick = source["quick"];
	        this.nowMain = source["nowMain"];
	        this.nowQuick = source["nowQuick"];
	    }
	}
	export class Need {
	    frames?: number[];
	    guides?: string[];
	
	    static createFrom(source: any = {}) {
	        return new Need(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.frames = source["frames"];
	        this.guides = source["guides"];
	    }
	}
	export class Look {
	    at: number;
	    before: string;
	    after: string;
	
	    static createFrom(source: any = {}) {
	        return new Look(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.at = source["at"];
	        this.before = source["before"];
	        this.after = source["after"];
	    }
	}
	export class NewPart {
	    title?: string;
	    request: string;
	    after: string;
	    seconds: number;
	    script?: string;
	    audio?: string;
	    file?: number;
	    cost?: string;
	    engine?: string;
	    voice: voice.Choice;
	    sounds?: boolean;
	    approve?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new NewPart(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.request = source["request"];
	        this.after = source["after"];
	        this.seconds = source["seconds"];
	        this.script = source["script"];
	        this.audio = source["audio"];
	        this.file = source["file"];
	        this.cost = source["cost"];
	        this.engine = source["engine"];
	        this.voice = this.convertValues(source["voice"], voice.Choice);
	        this.sounds = source["sounds"];
	        this.approve = source["approve"];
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
	export class OwnVoice {
	    file: number;
	    line?: string;
	
	    static createFrom(source: any = {}) {
	        return new OwnVoice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.file = source["file"];
	        this.line = source["line"];
	    }
	}
	export class Sentence {
	    beat: string;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new Sentence(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.beat = source["beat"];
	        this.text = source["text"];
	    }
	}
	export class AgentProposal {
	    summary: string;
	    edits: plan.Edit[];
	    say?: Sentence[];
	    media?: draft.need[];
	    cost?: string;
	    found?: Record<string, plan.Asset>;
	    voice?: OwnVoice;
	    voiceOf?: string;
	    extend?: NewPart[];
	    revision: string;
	    looks?: Look[];
	    ok?: boolean;
	    need?: Need;
	
	    static createFrom(source: any = {}) {
	        return new AgentProposal(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.summary = source["summary"];
	        this.edits = this.convertValues(source["edits"], plan.Edit);
	        this.say = this.convertValues(source["say"], Sentence);
	        this.media = this.convertValues(source["media"], draft.need);
	        this.cost = source["cost"];
	        this.found = this.convertValues(source["found"], plan.Asset, true);
	        this.voice = this.convertValues(source["voice"], OwnVoice);
	        this.voiceOf = source["voiceOf"];
	        this.extend = this.convertValues(source["extend"], NewPart);
	        this.revision = source["revision"];
	        this.looks = this.convertValues(source["looks"], Look);
	        this.ok = source["ok"];
	        this.need = this.convertValues(source["need"], Need);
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
	export class AgentTurn {
	    role: string;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new AgentTurn(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.role = source["role"];
	        this.text = source["text"];
	    }
	}
	export class AgentRequest {
	    engine: string;
	    text: string;
	    at: number;
	    selected: plan.Ref[];
	    only: boolean;
	    frame: boolean;
	    history: AgentTurn[];
	    files?: string[];
	    full?: boolean;
	    own?: string[];
	
	    static createFrom(source: any = {}) {
	        return new AgentRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.engine = source["engine"];
	        this.text = source["text"];
	        this.at = source["at"];
	        this.selected = this.convertValues(source["selected"], plan.Ref);
	        this.only = source["only"];
	        this.frame = source["frame"];
	        this.history = this.convertValues(source["history"], AgentTurn);
	        this.files = source["files"];
	        this.full = source["full"];
	        this.own = source["own"];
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
	
	export class AudioGuess {
	    audio: boolean;
	    name: string;
	    seconds: number;
	    as: string;
	
	    static createFrom(source: any = {}) {
	        return new AudioGuess(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.audio = source["audio"];
	        this.name = source["name"];
	        this.seconds = source["seconds"];
	        this.as = source["as"];
	    }
	}
	export class CharacterInfo {
	    id: string;
	    name: string;
	    data: string;
	
	    static createFrom(source: any = {}) {
	        return new CharacterInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.data = source["data"];
	    }
	}
	export class Connection {
	    id: string;
	    name: string;
	    gives: string;
	    cost: string;
	    page: string;
	    set: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Connection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.gives = source["gives"];
	        this.cost = source["cost"];
	        this.page = source["page"];
	        this.set = source["set"];
	    }
	}
	export class EditResult {
	    thumbnails?: Record<string, string>;
	    revision: string;
	    doc: string;
	    plan: string;
	    ref: plan.Ref;
	    issues: validate.Issue[];
	
	    static createFrom(source: any = {}) {
	        return new EditResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.thumbnails = source["thumbnails"];
	        this.revision = source["revision"];
	        this.doc = source["doc"];
	        this.plan = source["plan"];
	        this.ref = this.convertValues(source["ref"], plan.Ref);
	        this.issues = this.convertValues(source["issues"], validate.Issue);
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
	export class FontImport {
	    font: string;
	    edit: EditResult;
	
	    static createFrom(source: any = {}) {
	        return new FontImport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.font = source["font"];
	        this.edit = this.convertValues(source["edit"], EditResult);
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
	export class FoundItem {
	    ref: string;
	    title: string;
	    kind: string;
	    preview: string;
	    author: string;
	    source: string;
	    license: string;
	    unknown: boolean;
	    seconds?: number;
	
	    static createFrom(source: any = {}) {
	        return new FoundItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ref = source["ref"];
	        this.title = source["title"];
	        this.kind = source["kind"];
	        this.preview = source["preview"];
	        this.author = source["author"];
	        this.source = source["source"];
	        this.license = source["license"];
	        this.unknown = source["unknown"];
	        this.seconds = source["seconds"];
	    }
	}
	export class FoundMedia {
	    items: FoundItem[];
	    noKey: string[];
	    failed: string[];
	
	    static createFrom(source: any = {}) {
	        return new FoundMedia(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], FoundItem);
	        this.noKey = source["noKey"];
	        this.failed = source["failed"];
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
	export class Line {
	    id: string;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new Line(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.text = source["text"];
	    }
	}
	
	export class MediaNote {
	    shows: string;
	    use: string;
	    must: boolean;
	    hidden: boolean;
	
	    static createFrom(source: any = {}) {
	        return new MediaNote(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.shows = source["shows"];
	        this.use = source["use"];
	        this.must = source["must"];
	        this.hidden = source["hidden"];
	    }
	}
	
	
	export class NewVideo {
	    audio: string;
	    idea: string;
	    seconds: number;
	    voice: voice.Choice;
	    language: string;
	    format: string;
	    engine: string;
	    background: plan.Background;
	    backgroundFile: string;
	    character: string;
	    ownOnly: boolean;
	    mine: draft.Mine[];
	    sounds: boolean;
	    music: string;
	    approve: boolean;
	
	    static createFrom(source: any = {}) {
	        return new NewVideo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.audio = source["audio"];
	        this.idea = source["idea"];
	        this.seconds = source["seconds"];
	        this.voice = this.convertValues(source["voice"], voice.Choice);
	        this.language = source["language"];
	        this.format = source["format"];
	        this.engine = source["engine"];
	        this.background = this.convertValues(source["background"], plan.Background);
	        this.backgroundFile = source["backgroundFile"];
	        this.character = source["character"];
	        this.ownOnly = source["ownOnly"];
	        this.mine = this.convertValues(source["mine"], draft.Mine);
	        this.sounds = source["sounds"];
	        this.music = source["music"];
	        this.approve = source["approve"];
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
	export class OwnFile {
	    path: string;
	    name: string;
	    video: boolean;
	    thumb?: string;
	
	    static createFrom(source: any = {}) {
	        return new OwnFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.video = source["video"];
	        this.thumb = source["thumb"];
	    }
	}
	export class OwnFiles {
	    files: OwnFile[];
	    skipped: media.Skipped[];
	
	    static createFrom(source: any = {}) {
	        return new OwnFiles(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.files = this.convertValues(source["files"], OwnFile);
	        this.skipped = this.convertValues(source["skipped"], media.Skipped);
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
	    modified: number;
	    skillDir: string;
	    thumbnailOf?: string;
	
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
	        this.modified = source["modified"];
	        this.skillDir = source["skillDir"];
	        this.thumbnailOf = source["thumbnailOf"];
	    }
	}
	export class RecordWays {
	    steps: string;
	    hidden: string;
	    asks: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RecordWays(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.steps = source["steps"];
	        this.hidden = source["hidden"];
	        this.asks = source["asks"];
	    }
	}
	export class Recording {
	    what: string;
	    url: string;
	    mine: boolean;
	    folder: string;
	    run: string;
	    steps: string;
	    still: boolean;
	    seconds: number;
	    format: string;
	
	    static createFrom(source: any = {}) {
	        return new Recording(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.what = source["what"];
	        this.url = source["url"];
	        this.mine = source["mine"];
	        this.folder = source["folder"];
	        this.run = source["run"];
	        this.steps = source["steps"];
	        this.still = source["still"];
	        this.seconds = source["seconds"];
	        this.format = source["format"];
	    }
	}
	
	export class Settings {
	    theme: string;
	    lastProject: string;
	    recent: string[];
	    saveFolder: string;
	    voice: voice.Choice;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.theme = source["theme"];
	        this.lastProject = source["lastProject"];
	        this.recent = source["recent"];
	        this.saveFolder = source["saveFolder"];
	        this.voice = this.convertValues(source["voice"], voice.Choice);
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
	export class Setup {
	    script: string;
	    beats: number;
	    lines: Line[];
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
	        this.lines = this.convertValues(source["lines"], Line);
	        this.narration = source["narration"];
	        this.transcribed = source["transcribed"];
	        this.timed = source["timed"];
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
	export class Sketch {
	    file: string;
	    name: string;
	    picture: string;
	
	    static createFrom(source: any = {}) {
	        return new Sketch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.file = source["file"];
	        this.name = source["name"];
	        this.picture = source["picture"];
	    }
	}
	export class SongList {
	    mood: string;
	    moods: string[];
	    songs: sound.Song[];
	
	    static createFrom(source: any = {}) {
	        return new SongList(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mood = source["mood"];
	        this.moods = source["moods"];
	        this.songs = this.convertValues(source["songs"], sound.Song);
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
	export class SoundGroup {
	    id: string;
	    name: string;
	    when: string;
	    sounds: sound.Entry[];
	
	    static createFrom(source: any = {}) {
	        return new SoundGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.when = source["when"];
	        this.sounds = this.convertValues(source["sounds"], sound.Entry);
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
	export class Thumb {
	    dir: string;
	    picture: string;
	    words: string;
	    data: string;
	
	    static createFrom(source: any = {}) {
	        return new Thumb(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dir = source["dir"];
	        this.picture = source["picture"];
	        this.words = source["words"];
	        this.data = source["data"];
	    }
	}
	export class UsedAudio {
	    edit: EditResult;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new UsedAudio(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.edit = this.convertValues(source["edit"], EditResult);
	        this.note = source["note"];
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
	export class Voice {
	    peaks: number[];
	    words: transcript.Word[];
	
	    static createFrom(source: any = {}) {
	        return new Voice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.peaks = source["peaks"];
	        this.words = this.convertValues(source["words"], transcript.Word);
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

export namespace media {
	
	export class Moment {
	    from: number;
	    to: number;
	    shows: string;
	
	    static createFrom(source: any = {}) {
	        return new Moment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.to = source["to"];
	        this.shows = source["shows"];
	    }
	}
	export class Part {
	    shows: string;
	    x: number;
	    y: number;
	    closer?: number;
	
	    static createFrom(source: any = {}) {
	        return new Part(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.shows = source["shows"];
	        this.x = source["x"];
	        this.y = source["y"];
	        this.closer = source["closer"];
	    }
	}
	export class File {
	    id: string;
	    name: string;
	    kind: string;
	    width?: number;
	    height?: number;
	    duration?: number;
	    clear?: boolean;
	    sum?: string;
	    shows?: string;
	    words?: string;
	    parts?: Part[];
	    moments?: Moment[];
	    poor?: string;
	    byHand?: boolean;
	    use?: string;
	    must?: boolean;
	    hidden?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new File(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.duration = source["duration"];
	        this.clear = source["clear"];
	        this.sum = source["sum"];
	        this.shows = source["shows"];
	        this.words = source["words"];
	        this.parts = this.convertValues(source["parts"], Part);
	        this.moments = this.convertValues(source["moments"], Moment);
	        this.poor = source["poor"];
	        this.byHand = source["byHand"];
	        this.use = source["use"];
	        this.must = source["must"];
	        this.hidden = source["hidden"];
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
	export class Skipped {
	    name: string;
	    why: string;
	
	    static createFrom(source: any = {}) {
	        return new Skipped(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.why = source["why"];
	    }
	}

}

export namespace plan {
	
	export class Spot {
	    at: number;
	    x: number;
	    y: number;
	    click?: boolean;
	    until?: number;
	
	    static createFrom(source: any = {}) {
	        return new Spot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.at = source["at"];
	        this.x = source["x"];
	        this.y = source["y"];
	        this.click = source["click"];
	        this.until = source["until"];
	    }
	}
	export class Asset {
	    file: string;
	    kind: string;
	    source: string;
	    sourceUrl: string;
	    license: string;
	    author?: string;
	    fetched: string;
	    duration?: number;
	    spots?: Spot[];
	
	    static createFrom(source: any = {}) {
	        return new Asset(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.file = source["file"];
	        this.kind = source["kind"];
	        this.source = source["source"];
	        this.sourceUrl = source["sourceUrl"];
	        this.license = source["license"];
	        this.author = source["author"];
	        this.fetched = source["fetched"];
	        this.duration = source["duration"];
	        this.spots = this.convertValues(source["spots"], Spot);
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
	export class Background {
	    color?: string;
	    asset?: string;
	    dim?: number;
	
	    static createFrom(source: any = {}) {
	        return new Background(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.color = source["color"];
	        this.asset = source["asset"];
	        this.dim = source["dim"];
	    }
	}
	export class CameraPoint {
	    at: number;
	    x: number;
	    y: number;
	    closer: number;
	    dur?: number;
	
	    static createFrom(source: any = {}) {
	        return new CameraPoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.at = source["at"];
	        this.x = source["x"];
	        this.y = source["y"];
	        this.closer = source["closer"];
	        this.dur = source["dur"];
	    }
	}
	export class Card {
	    style: string;
	    name?: string;
	    handle?: string;
	    avatar?: string;
	    outlet?: string;
	    title?: string;
	    text?: string;
	    mark?: string[];
	    stats?: boolean;
	    at?: number;
	
	    static createFrom(source: any = {}) {
	        return new Card(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.style = source["style"];
	        this.name = source["name"];
	        this.handle = source["handle"];
	        this.avatar = source["avatar"];
	        this.outlet = source["outlet"];
	        this.title = source["title"];
	        this.text = source["text"];
	        this.mark = source["mark"];
	        this.stats = source["stats"];
	        this.at = source["at"];
	    }
	}
	export class DiagramArrow {
	    from: string;
	    to: string;
	    at?: number;
	    color?: string;
	
	    static createFrom(source: any = {}) {
	        return new DiagramArrow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.to = source["to"];
	        this.at = source["at"];
	        this.color = source["color"];
	    }
	}
	export class DiagramItem {
	    id: string;
	    text?: string;
	    kind?: string;
	    x: number;
	    y: number;
	    w?: number;
	    h?: number;
	    color?: string;
	    at?: number;
	
	    static createFrom(source: any = {}) {
	        return new DiagramItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.text = source["text"];
	        this.kind = source["kind"];
	        this.x = source["x"];
	        this.y = source["y"];
	        this.w = source["w"];
	        this.h = source["h"];
	        this.color = source["color"];
	        this.at = source["at"];
	    }
	}
	export class Sound {
	    at: number;
	    asset?: string;
	    gain?: number;
	    from?: number;
	    dur?: number;
	    hush?: number;
	
	    static createFrom(source: any = {}) {
	        return new Sound(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.at = source["at"];
	        this.asset = source["asset"];
	        this.gain = source["gain"];
	        this.from = source["from"];
	        this.dur = source["dur"];
	        this.hush = source["hush"];
	    }
	}
	export class Face {
	    brows?: string;
	    eyes?: string;
	    gaze?: string;
	    mouth?: string;
	    mark?: string;
	
	    static createFrom(source: any = {}) {
	        return new Face(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.brows = source["brows"];
	        this.eyes = source["eyes"];
	        this.gaze = source["gaze"];
	        this.mouth = source["mouth"];
	        this.mark = source["mark"];
	    }
	}
	export class Overlay {
	    typeface?: string;
	    type: string;
	    text?: string;
	    at?: number;
	    dur?: number;
	    style?: string;
	    x?: number;
	    y?: number;
	    tx?: number;
	    ty?: number;
	    rot?: number;
	    scale?: number;
	    asset?: string;
	    enter?: string;
	    exit?: string;
	    move?: string;
	    color?: string;
	    mood?: string;
	    flip?: boolean;
	    face?: Face;
	    size?: number;
	    w?: number;
	    weight?: number;
	    align?: string;
	    outline?: string;
	    fill?: string;
	
	    static createFrom(source: any = {}) {
	        return new Overlay(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.typeface = source["typeface"];
	        this.type = source["type"];
	        this.text = source["text"];
	        this.at = source["at"];
	        this.dur = source["dur"];
	        this.style = source["style"];
	        this.x = source["x"];
	        this.y = source["y"];
	        this.tx = source["tx"];
	        this.ty = source["ty"];
	        this.rot = source["rot"];
	        this.scale = source["scale"];
	        this.asset = source["asset"];
	        this.enter = source["enter"];
	        this.exit = source["exit"];
	        this.move = source["move"];
	        this.color = source["color"];
	        this.mood = source["mood"];
	        this.flip = source["flip"];
	        this.face = this.convertValues(source["face"], Face);
	        this.size = source["size"];
	        this.w = source["w"];
	        this.weight = source["weight"];
	        this.align = source["align"];
	        this.outline = source["outline"];
	        this.fill = source["fill"];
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
	export class Visual {
	    type: string;
	    text?: string;
	    subtitle?: string;
	    title?: string;
	    emoji?: string;
	    code?: string;
	    lang?: string;
	    reveal?: string;
	    highlight?: number[];
	    asset?: string;
	    trim?: number[];
	    muted?: boolean;
	    typeface?: string;
	    font?: string;
	    fit?: string;
	    focusX?: number;
	    focusY?: number;
	    closer?: number;
	    bg?: string;
	    enter?: string;
	    vs?: string;
	    cards?: Card[];
	    items?: DiagramItem[];
	    arrows?: DiagramArrow[];
	    from?: number;
	    to?: number;
	    decimals?: number;
	    prefix?: string;
	    suffix?: string;
	    zoom?: string;
	    zoomAt?: number;
	    camera?: CameraPoint[];
	    transition?: string;
	    backdrop?: Background;
	    dx?: number;
	    dy?: number;
	    scale?: number;
	    rot?: number;
	
	    static createFrom(source: any = {}) {
	        return new Visual(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.text = source["text"];
	        this.subtitle = source["subtitle"];
	        this.title = source["title"];
	        this.emoji = source["emoji"];
	        this.code = source["code"];
	        this.lang = source["lang"];
	        this.reveal = source["reveal"];
	        this.highlight = source["highlight"];
	        this.asset = source["asset"];
	        this.trim = source["trim"];
	        this.muted = source["muted"];
	        this.typeface = source["typeface"];
	        this.font = source["font"];
	        this.fit = source["fit"];
	        this.focusX = source["focusX"];
	        this.focusY = source["focusY"];
	        this.closer = source["closer"];
	        this.bg = source["bg"];
	        this.enter = source["enter"];
	        this.vs = source["vs"];
	        this.cards = this.convertValues(source["cards"], Card);
	        this.items = this.convertValues(source["items"], DiagramItem);
	        this.arrows = this.convertValues(source["arrows"], DiagramArrow);
	        this.from = source["from"];
	        this.to = source["to"];
	        this.decimals = source["decimals"];
	        this.prefix = source["prefix"];
	        this.suffix = source["suffix"];
	        this.zoom = source["zoom"];
	        this.zoomAt = source["zoomAt"];
	        this.camera = this.convertValues(source["camera"], CameraPoint);
	        this.transition = source["transition"];
	        this.backdrop = this.convertValues(source["backdrop"], Background);
	        this.dx = source["dx"];
	        this.dy = source["dy"];
	        this.scale = source["scale"];
	        this.rot = source["rot"];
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
	export class Ref {
	    beat: string;
	    kind: string;
	    index: number;
	
	    static createFrom(source: any = {}) {
	        return new Ref(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.beat = source["beat"];
	        this.kind = source["kind"];
	        this.index = source["index"];
	    }
	}
	export class Edit {
	    op: string;
	    ref: Ref;
	    start: number;
	    end: number;
	    t: number;
	    visual?: Visual;
	    overlay?: Overlay;
	    sound?: Sound;
	    word?: string;
	    field?: string;
	    value?: number[];
	
	    static createFrom(source: any = {}) {
	        return new Edit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.op = source["op"];
	        this.ref = this.convertValues(source["ref"], Ref);
	        this.start = source["start"];
	        this.end = source["end"];
	        this.t = source["t"];
	        this.visual = this.convertValues(source["visual"], Visual);
	        this.overlay = this.convertValues(source["overlay"], Overlay);
	        this.sound = this.convertValues(source["sound"], Sound);
	        this.word = source["word"];
	        this.field = source["field"];
	        this.value = source["value"];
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

export namespace project {
	
	export class Drafting {
	    pid: number;
	    step: string;
	    have: number;
	    need: number;
	
	    static createFrom(source: any = {}) {
	        return new Drafting(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pid = source["pid"];
	        this.step = source["step"];
	        this.have = source["have"];
	        this.need = source["need"];
	    }
	}

}

export namespace publish {
	
	export class Chapter {
	    beat?: string;
	    at: number;
	    title: string;
	
	    static createFrom(source: any = {}) {
	        return new Chapter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.beat = source["beat"];
	        this.at = source["at"];
	        this.title = source["title"];
	    }
	}
	export class Kit {
	    titles: string[];
	    description: string;
	    tags: string[];
	    chapters?: Chapter[];
	
	    static createFrom(source: any = {}) {
	        return new Kit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.titles = source["titles"];
	        this.description = source["description"];
	        this.tags = source["tags"];
	        this.chapters = this.convertValues(source["chapters"], Chapter);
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
	export class Ready {
	    titles: string[];
	    description: string;
	    tags: string[];
	    chapters?: Chapter[];
	    dir: string;
	    full: string;
	    subtitles: string;
	    notes: string[];
	
	    static createFrom(source: any = {}) {
	        return new Ready(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.titles = source["titles"];
	        this.description = source["description"];
	        this.tags = source["tags"];
	        this.chapters = this.convertValues(source["chapters"], Chapter);
	        this.dir = source["dir"];
	        this.full = source["full"];
	        this.subtitles = source["subtitles"];
	        this.notes = source["notes"];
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
	export class ThumbOptions {
	    Engine: string;
	    Words: string;
	    Picture: string;
	    Character: string;
	    Change: string;
	
	    static createFrom(source: any = {}) {
	        return new ThumbOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Engine = source["Engine"];
	        this.Words = source["Words"];
	        this.Picture = source["Picture"];
	        this.Character = source["Character"];
	        this.Change = source["Change"];
	    }
	}

}

export namespace sound {
	
	export class Entry {
	    id: string;
	    name: string;
	    use: string;
	    words?: string[];
	    len: number;
	    author?: string;
	    license: string;
	    source?: string;
	    own?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Entry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.use = source["use"];
	        this.words = source["words"];
	        this.len = source["len"];
	        this.author = source["author"];
	        this.license = source["license"];
	        this.source = source["source"];
	        this.own = source["own"];
	    }
	}
	export class Song {
	    id: string;
	    title: string;
	    artist: string;
	    album?: string;
	    license: string;
	    page: string;
	    url: string;
	    moods: string[];
	    len: number;
	    bpm: number;
	    lufs: number;
	    steady: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Song(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.artist = source["artist"];
	        this.album = source["album"];
	        this.license = source["license"];
	        this.page = source["page"];
	        this.url = source["url"];
	        this.moods = source["moods"];
	        this.len = source["len"];
	        this.bpm = source["bpm"];
	        this.lufs = source["lufs"];
	        this.steady = source["steady"];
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
	    typeface?: string;
	    words?: number;
	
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
	        this.typeface = source["typeface"];
	        this.words = source["words"];
	    }
	}

}

export namespace transcript {
	
	export class Word {
	    text: string;
	    start: number;
	    end: number;
	
	    static createFrom(source: any = {}) {
	        return new Word(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.start = source["start"];
	        this.end = source["end"];
	    }
	}

}

export namespace update {
	
	export class Release {
	    version: string;
	    url: string;
	    news: string[];
	
	    static createFrom(source: any = {}) {
	        return new Release(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.url = source["url"];
	        this.news = source["news"];
	    }
	}

}

export namespace validate {
	
	export class Issue {
	    level: string;
	    beat?: string;
	    msg: string;
	
	    static createFrom(source: any = {}) {
	        return new Issue(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.level = source["level"];
	        this.beat = source["beat"];
	        this.msg = source["msg"];
	    }
	}

}

export namespace voice {
	
	export class Choice {
	    engine: string;
	    voice: string;
	    name?: string;
	    language: string;
	
	    static createFrom(source: any = {}) {
	        return new Choice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.engine = source["engine"];
	        this.voice = source["voice"];
	        this.name = source["name"];
	        this.language = source["language"];
	    }
	}
	export class Engine {
	    id: string;
	    name: string;
	    envKey?: string;
	    languages: string[];
	    currency?: string;
	    price?: number;
	    problem?: string;
	
	    static createFrom(source: any = {}) {
	        return new Engine(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.envKey = source["envKey"];
	        this.languages = source["languages"];
	        this.currency = source["currency"];
	        this.price = source["price"];
	        this.problem = source["problem"];
	    }
	}
	export class Voice {
	    id: string;
	    name: string;
	    about?: string;
	    sample?: string;
	
	    static createFrom(source: any = {}) {
	        return new Voice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.about = source["about"];
	        this.sample = source["sample"];
	    }
	}

}


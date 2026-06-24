export namespace api {
	
	export class UsageData {
	    SR?: number;
	    duration?: number;
	    input_video_duration?: number;
	    output_video_duration?: number;
	    video_count?: number;
	
	    static createFrom(source: any = {}) {
	        return new UsageData(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.SR = source["SR"];
	        this.duration = source["duration"];
	        this.input_video_duration = source["input_video_duration"];
	        this.output_video_duration = source["output_video_duration"];
	        this.video_count = source["video_count"];
	    }
	}

}

export namespace config {
	
	export class Config {
	    api_host: string;
	    api_token: string;
	    minio_endpoint: string;
	    minio_access_key: string;
	    minio_secret_key: string;
	    minio_bucket: string;
	    minio_use_ssl: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.api_host = source["api_host"];
	        this.api_token = source["api_token"];
	        this.minio_endpoint = source["minio_endpoint"];
	        this.minio_access_key = source["minio_access_key"];
	        this.minio_secret_key = source["minio_secret_key"];
	        this.minio_bucket = source["minio_bucket"];
	        this.minio_use_ssl = source["minio_use_ssl"];
	    }
	}

}

export namespace minio {
	
	export class UploadResult {
	    object_name: string;
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new UploadResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.object_name = source["object_name"];
	        this.url = source["url"];
	    }
	}

}

export namespace models {
	
	export class DurationRange {
	    min: number;
	    max: number;
	    step: number;
	    discrete?: number[];
	    is_range: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DurationRange(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.min = source["min"];
	        this.max = source["max"];
	        this.step = source["step"];
	        this.discrete = source["discrete"];
	        this.is_range = source["is_range"];
	    }
	}
	export class FieldConfig {
	    visible: boolean;
	    options?: string[];
	    default?: string;
	
	    static createFrom(source: any = {}) {
	        return new FieldConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.visible = source["visible"];
	        this.options = source["options"];
	        this.default = source["default"];
	    }
	}
	export class MediaTypeConfig {
	    type: string;
	    label: string;
	    accept_types: string;
	    extensions: string[];
	    max_count: number;
	    required: boolean;
	
	    static createFrom(source: any = {}) {
	        return new MediaTypeConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.label = source["label"];
	        this.accept_types = source["accept_types"];
	        this.extensions = source["extensions"];
	        this.max_count = source["max_count"];
	        this.required = source["required"];
	    }
	}
	export class ModelInfo {
	    name: string;
	    description: string;
	    help_link: string;
	    resolutions: string[];
	    default_resolution: string;
	    ratios: string[];
	    default_ratio: string;
	    duration_range: DurationRange;
	    has_watermark: boolean;
	    has_seed: boolean;
	    audio_setting?: FieldConfig;
	    prompt_extend?: FieldConfig;
	    audio?: FieldConfig;
	    shot_type?: FieldConfig;
	    negative_prompt?: FieldConfig;
	    media_types: MediaTypeConfig[];
	
	    static createFrom(source: any = {}) {
	        return new ModelInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.description = source["description"];
	        this.help_link = source["help_link"];
	        this.resolutions = source["resolutions"];
	        this.default_resolution = source["default_resolution"];
	        this.ratios = source["ratios"];
	        this.default_ratio = source["default_ratio"];
	        this.duration_range = this.convertValues(source["duration_range"], DurationRange);
	        this.has_watermark = source["has_watermark"];
	        this.has_seed = source["has_seed"];
	        this.audio_setting = this.convertValues(source["audio_setting"], FieldConfig);
	        this.prompt_extend = this.convertValues(source["prompt_extend"], FieldConfig);
	        this.audio = this.convertValues(source["audio"], FieldConfig);
	        this.shot_type = this.convertValues(source["shot_type"], FieldConfig);
	        this.negative_prompt = this.convertValues(source["negative_prompt"], FieldConfig);
	        this.media_types = this.convertValues(source["media_types"], MediaTypeConfig);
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

export namespace task {
	
	export class MediaRecord {
	    local_path: string;
	    remote_url: string;
	    media_type: string;
	    sha256: string;
	
	    static createFrom(source: any = {}) {
	        return new MediaRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.local_path = source["local_path"];
	        this.remote_url = source["remote_url"];
	        this.media_type = source["media_type"];
	        this.sha256 = source["sha256"];
	    }
	}
	export class TaskLog {
	    timestamp: number;
	    status_code?: number;
	    body?: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new TaskLog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timestamp = source["timestamp"];
	        this.status_code = source["status_code"];
	        this.body = source["body"];
	        this.error = source["error"];
	    }
	}
	export class Task {
	    id: string;
	    task_id: string;
	    model: string;
	    prompt: string;
	    media: MediaRecord[];
	    parameters: Record<string, any>;
	    request_url: string;
	    post_data: string;
	    status: string;
	    progress: string;
	    result_url: string;
	    local_video: string;
	    fail_reason: string;
	    usage?: api.UsageData;
	    submit_response: string;
	    poll_logs: TaskLog[];
	    created_at: number;
	    updated_at: number;
	
	    static createFrom(source: any = {}) {
	        return new Task(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.task_id = source["task_id"];
	        this.model = source["model"];
	        this.prompt = source["prompt"];
	        this.media = this.convertValues(source["media"], MediaRecord);
	        this.parameters = source["parameters"];
	        this.request_url = source["request_url"];
	        this.post_data = source["post_data"];
	        this.status = source["status"];
	        this.progress = source["progress"];
	        this.result_url = source["result_url"];
	        this.local_video = source["local_video"];
	        this.fail_reason = source["fail_reason"];
	        this.usage = this.convertValues(source["usage"], api.UsageData);
	        this.submit_response = source["submit_response"];
	        this.poll_logs = this.convertValues(source["poll_logs"], TaskLog);
	        this.created_at = source["created_at"];
	        this.updated_at = source["updated_at"];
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


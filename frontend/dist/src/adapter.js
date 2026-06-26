// AppAdapter - Communication adapter for both Wails IPC and HTTP API modes
// This allows the frontend to work in both desktop (Wails) and web (HTTP) modes

class AppAdapter {
    constructor() {
        // Detect if running in Wails desktop mode
        this.isDesktop = typeof window.go !== 'undefined' && window.go.main && window.go.main.App;
        this.baseUrl = '';
        this.ws = null;
        this.wsCallbacks = new Map();
        
        if (!this.isDesktop) {
            // Web mode - determine base URL
            this.baseUrl = window.location.origin;
            try { this.connectWebSocket(); } catch(e) { console.error('WebSocket init error:', e); }
        }
        
        console.log(`AppAdapter initialized in ${this.isDesktop ? 'desktop' : 'web'} mode`);
    }
    
    // WebSocket connection for web mode
    connectWebSocket() {
        if (this.isDesktop) return;
        
        const wsProtocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const wsUrl = `${wsProtocol}//${window.location.host}/ws/tasks`;
        try {
            this.ws = new WebSocket(wsUrl);
        } catch(e) {
            console.error('WebSocket connection failed:', e);
            this.ws = null;
            return;
        }
        
        this.ws.onopen = () => {
            console.log('WebSocket connected');
        };
        
        this.ws.onmessage = (event) => {
            try {
                const data = event.data;
                // Trigger all registered callbacks
                this.wsCallbacks.forEach((callback) => {
                    callback(data);
                });
            } catch (e) {
                console.error('WebSocket message error:', e);
            }
        };
        
        this.ws.onclose = () => {
            console.log('WebSocket disconnected, reconnecting in 3s...');
            setTimeout(() => this.connectWebSocket(), 3000);
        };
        
        this.ws.onerror = (error) => {
            console.error('WebSocket error:', error);
        }
    }
    
    // Register WebSocket callback
    onTaskUpdate(callback) {
        if (this.isDesktop) {
            // Wails mode - use runtime events
            window.runtime.EventsOn('task:updated', callback);
        } else {
            // Web mode - use WebSocket
            const id = Date.now().toString();
            this.wsCallbacks.set(id, callback);
            return id;
        }
    }
    
    onTaskSuccess(callback) {
        if (this.isDesktop) {
            window.runtime.EventsOn('task:success', callback);
        } else {
            // In web mode, we detect success from task:updated events
            this.onTaskUpdate((data) => {
                try {
                    const task = JSON.parse(data);
                    if (task.status === 'success') {
                        callback(data);
                    }
                } catch (e) {}
            });
        }
    }
    
    onTaskFailed(callback) {
        if (this.isDesktop) {
            window.runtime.EventsOn('task:failed', callback);
        } else {
            // In web mode, we detect failure from task:updated events
            this.onTaskUpdate((data) => {
                try {
                    const task = JSON.parse(data);
                    if (task.status === 'failed') {
                        callback(data);
                    }
                } catch (e) {}
            });
        }
    }
    
    // HTTP helper
    async fetchApi(path, options = {}) {
        const url = `${this.baseUrl}${path}`;
        const response = await fetch(url, {
            headers: {
                'Content-Type': 'application/json',
                ...options.headers
            },
            ...options
        });
        
        if (!response.ok) {
            const error = await response.json().catch(() => ({ error: response.statusText }));
            throw new Error(error.error || 'Request failed');
        }
        
        return response.json();
    }
    
    // Config API
    async LoadConfig() {
        if (this.isDesktop) {
            return window.go.main.App.LoadConfig();
        }
        return this.fetchApi('/api/config');
    }
    
    async SaveConfig(cfg) {
        if (this.isDesktop) {
            return window.go.main.App.SaveConfig(cfg);
        }
        return this.fetchApi('/api/config', {
            method: 'POST',
            body: JSON.stringify(cfg)
        });
    }
    
    async TestMinIOConnection(cfg) {
        if (this.isDesktop) {
            return window.go.main.App.TestMinIOConnection(cfg);
        }
        return this.fetchApi('/api/config/test-minio', {
            method: 'POST',
            body: JSON.stringify(cfg)
        });
    }
    
    // Model API
    async GetModelNames() {
        if (this.isDesktop) {
            return window.go.main.App.GetModelNames();
        }
        return this.fetchApi('/api/models');
    }
    
    async GetModelInfo(modelName) {
        if (this.isDesktop) {
            return window.go.main.App.GetModelInfo(modelName);
        }
        return this.fetchApi(`/api/models?name=${encodeURIComponent(modelName)}`);
    }
    
    async ReloadModels() {
        if (this.isDesktop) {
            return window.go.main.App.ReloadModels();
        }
        return this.fetchApi('/api/models/reload', { method: 'POST' });
    }
    
    // Task API
    async GetTaskList() {
        if (this.isDesktop) {
            return window.go.main.App.GetTaskList();
        }
        return this.fetchApi('/api/tasks');
    }
    
    async GetTaskDetail(taskID) {
        if (this.isDesktop) {
            return window.go.main.App.GetTaskDetail(taskID);
        }
        return this.fetchApi(`/api/tasks/detail?id=${encodeURIComponent(taskID)}`);
    }
    
    async SubmitVideoTask(requestJSON) {
        if (this.isDesktop) {
            return window.go.main.App.SubmitVideoTask(requestJSON);
        }
        return this.fetchApi('/api/tasks/submit', {
            method: 'POST',
            body: requestJSON
        });
    }
    
    async GetVideoPath(taskID) {
        if (this.isDesktop) {
            return window.go.main.App.GetVideoPath(taskID);
        }
        // In web mode, return the API URL for the video
        const task = await this.GetTaskDetail(taskID);
        if (task && task.result_url) {
            return task.result_url;
        }
        return '';
    }
    
    // File API
    async GetFilePreviewURL(filePath) {
        if (this.isDesktop) {
            return window.go.main.App.GetFilePreviewURL(filePath);
        }
        // In web mode, return the API URL
        return `${this.baseUrl}/api/file/preview?path=${encodeURIComponent(filePath)}`;
    }
    
    async GetFileAsDataURL(filePath) {
        if (this.isDesktop) {
            return window.go.main.App.GetFileAsDataURL(filePath);
        }
        const result = await this.fetchApi(`/api/file/data-url?path=${encodeURIComponent(filePath)}`);
        return result.data_url;
    }
    
    async ComputeFileSHA256(filePath) {
        if (this.isDesktop) {
            return window.go.main.App.ComputeFileSHA256(filePath);
        }
        const result = await this.fetchApi(`/api/file/sha256?path=${encodeURIComponent(filePath)}`);
        return result.sha256;
    }
    
    async UploadFileToMinIO(filePath, sha256Hash) {
        if (this.isDesktop) {
            return window.go.main.App.UploadFileToMinIO(filePath, sha256Hash);
        }
        // In web mode, upload via multipart form
        // This requires a different approach - the file needs to be sent from the client
        throw new Error('File upload in web mode should use the upload form endpoint');
    }
    
    // File upload for web mode (from browser)
    async uploadFile(file) {
        if (this.isDesktop) {
            throw new Error('Use UploadFileToMinIO in desktop mode');
        }
        
        const formData = new FormData();
        formData.append('file', file);
        
        const response = await fetch(`${this.baseUrl}/api/file/upload`, {
            method: 'POST',
            body: formData
        });
        
        if (!response.ok) {
            const error = await response.json().catch(() => ({ error: response.statusText }));
            throw new Error(error.error || 'Upload failed');
        }
        
        return response.json();
    }
    
    // Desktop-only APIs
    async OpenFileDialog(mediaType, acceptTypes, extensions) {
        if (this.isDesktop) {
            return window.go.main.App.OpenFileDialog(mediaType, acceptTypes, extensions || []);
        }
        throw new Error('OpenFileDialog is not available in web mode. Use file input instead.');
    }
    
    async OpenVideoFile(path) {
        if (this.isDesktop) {
            return window.go.main.App.OpenVideoFile(path);
        }
        // In web mode, open URL in new tab
        if (path.startsWith('http://') || path.startsWith('https://')) {
            window.open(path, '_blank');
        } else {
            // For local files, open the preview URL
            const url = await this.GetFilePreviewURL(path);
            window.open(url, '_blank');
        }
    }
    
    ShowError(title, message) {
        if (this.isDesktop) {
            window.go.main.App.ShowError(title, message);
        } else {
            // In web mode, use custom modal or alert
            showToast(`${title}: ${message}`, 'error');
        }
    }
    
    ShowInfo(title, message) {
        if (this.isDesktop) {
            window.go.main.App.ShowInfo(title, message);
        } else {
            showToast(`${title}: ${message}`, 'info');
        }
    }
}

// Create global instance
const bridge = new AppAdapter();

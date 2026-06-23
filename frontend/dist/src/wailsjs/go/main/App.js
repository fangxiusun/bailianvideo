// Wails Go bindings - auto-generated during build
// Stub for development; replaced by wails generate module
if (!window.go) window.go = {};
if (!window.go.main) window.go.main = {};
if (!window.go.main.App) {
    window.go.main.App = new Proxy({}, {
        get: function(target, prop) {
            return function() {
                return Promise.reject(new Error("Go bindings not generated. Run 'wails build' or 'wails dev' first."));
            };
        }
    });
}
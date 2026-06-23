if (!window.runtime) {
    window.runtime = {
        EventsOn: function(event, callback) {
            window.addEventListener("wails:event:" + event, function(e) { callback(e.detail); });
        },
        EventsEmit: function(event, data) {
            window.dispatchEvent(new CustomEvent("wails:event:" + event, { detail: data }));
        }
    };
}
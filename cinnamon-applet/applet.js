const Applet = imports.ui.applet;
const PopupMenu = imports.ui.popupMenu;
const St = imports.gi.St;
const Gio = imports.gi.Gio;
const GLib = imports.gi.GLib;

const SOCKET = GLib.getenv('XDG_RUNTIME_DIR')
    ? GLib.build_filenamev([GLib.getenv('XDG_RUNTIME_DIR'), 'codex-usage-monitor', 'monitor.sock'])
    : GLib.build_filenamev([GLib.get_tmp_dir(), 'codex-usage-monitor-' + GLib.get_user_name(), 'monitor.sock']);

function readStatus(action) {
    const client = new Gio.SocketClient();
    const address = new Gio.UnixSocketAddress({path: SOCKET});
    let connection = null;
    try {
        connection = client.connect(address, null);
    } catch (e) {
        return null;
    }
    try {
        const output = connection.get_output_stream();
        const input = connection.get_input_stream();
        output.write_all(new Uint8Array(new TextEncoder().encode(JSON.stringify({action: action}) + '\n')), null);
        let chunks = [];
        while (true) {
            const bytes = input.read_bytes(4096, null);
            const part = bytes.get_data();
            if (!part || part.length === 0) break;
            for (let i = 0; i < part.length; i++) { if (part[i] === 10) { chunks.push(part.slice(0, i)); return JSON.parse(new TextDecoder().decode(concat(chunks))); } }
            chunks.push(part);
            if (chunks.reduce((n, x) => n + x.length, 0) > 65536) break;
        }
    } catch (e) { return null; }
    finally { if (connection) connection.close(null); }
    return null;
}

function concat(parts) {
    let size = parts.reduce((n, x) => n + x.length, 0), out = new Uint8Array(size), at = 0;
    for (const p of parts) { out.set(p, at); at += p.length; }
    return out;
}

function addPopupItem(menu, text, options) {
    const item = new PopupMenu.PopupMenuItem(text, options || {reactive: false});
    if (item.label) item.label.set_style('color: #ffffff;');
    menu.addMenuItem(item);
    return item;
}

function MyApplet(metadata, orientation, panelHeight, instanceId) {
    this._init(metadata, orientation, panelHeight, instanceId);
}

MyApplet.prototype = {
    __proto__: Applet.TextApplet.prototype,

    _init: function(metadata, orientation, panelHeight, instanceId) {
        Applet.TextApplet.prototype._init.call(this, orientation, panelHeight, instanceId);
        this.set_applet_label('Codex');
        this.set_applet_tooltip('Codex usage');
        this.menuManager = new PopupMenu.PopupMenuManager(this);
        this.menu = new Applet.AppletPopupMenu(this, orientation);
        this.menuManager.addMenu(this.menu);
        this._timer = GLib.timeout_add_seconds(GLib.PRIORITY_DEFAULT, 30, () => {
            if (this.menu.isOpen) this._refresh(false);
            return GLib.SOURCE_CONTINUE;
        });
    },

    on_applet_clicked: function() {
        this._refresh(false);
        this.menu.toggle();
    },

    on_applet_removed_from_panel: function() {
        if (this._timer) GLib.source_remove(this._timer);
    },

    _refresh: function(manual) {
        const status = readStatus(manual ? 'refresh' : 'get_status');
        this.menu.removeAll();
        if (!status) {
            addPopupItem(this.menu, 'Monitor unavailable — start the user service');
            this.set_applet_label('Codex');
            return;
        }
        if (!status.available) addPopupItem(this.menu, status.error || 'Usage unavailable');
        if (status.stale) addPopupItem(this.menu, 'Stale data · refresh failed');
        if (status.error && status.available) addPopupItem(this.menu, status.error);
        if (status.buckets) for (const bucket of status.buckets) {
            addPopupItem(this.menu, bucket.label);
            addPopupItem(this.menu, 'Used ' + bucket.usedPercent.toFixed(1) + '% · Remaining ' + bucket.remainingPercent.toFixed(1) + '%');
            if (bucket.resetsAt) addPopupItem(this.menu, 'Resets ' + new Date(bucket.resetsAt).toLocaleString());
        }
        this.menu.addMenuItem(new PopupMenu.PopupSeparatorMenuItem());
        const refreshItem = new PopupMenu.PopupMenuItem('Refresh');
        if (refreshItem.label) refreshItem.label.set_style('color: #ffffff;');
        refreshItem.connect('activate', () => this._refresh(true));
        this.menu.addMenuItem(refreshItem);
        const max = status.available && status.buckets.length ? Math.max(...status.buckets.map(b => b.usedPercent)) : null;
        this.set_applet_label(status.stale ? 'Codex stale' : (max === null ? 'Codex' : 'Codex ' + Math.round(max) + '%'));
    }
};

function main(metadata, orientation, panelHeight, instanceId) {
    return new MyApplet(metadata, orientation, panelHeight, instanceId);
}

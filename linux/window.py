# The Linux window of Let's Play Radio. It shows the launcher's page in
# WebKitGTK, so the window has the launcher's own icon and needs no browser.
# The launcher starts it, and ends when it does.
# Usage: HFL_URL=address window.py folder-for-the-page's-data
import os
import signal
import sys
from urllib.parse import urlsplit

URL = os.environ.pop("HFL_URL")
# Drawing through the graphics card leaves the window empty on some virtual
# machines and drivers, and these pages do not need it.
os.environ["WEBKIT_DISABLE_DMABUF_RENDERER"] = "1"

import gi

gi.require_version("Gtk", "3.0")
gi.require_version("Gdk", "3.0")
gi.require_version("WebKit2", "4.1")
from gi.repository import Gdk, Gio, GLib, Gtk, WebKit2

NAME = "Let's Play Radio"
home = urlsplit(URL)
GLib.set_prgname("lets-play-radio")  # ties the window to its menu entry and icon
GLib.set_application_name(NAME)
Gdk.set_program_class("lets-play-radio")
ok, _ = Gtk.init_check(None)
if not ok:
    sys.exit("no screen")
Gtk.Window.set_default_icon_name("lets-play-radio")

data = WebKit2.WebsiteDataManager(base_data_directory=sys.argv[1], base_cache_directory=sys.argv[1])
context = WebKit2.WebContext.new_with_website_data_manager(data)
context.set_cache_model(WebKit2.CacheModel.DOCUMENT_VIEWER)
settings = WebKit2.Settings(
    hardware_acceleration_policy=WebKit2.HardwareAccelerationPolicy.NEVER,
    javascript_can_access_clipboard=True,
    enable_back_forward_navigation_gestures=False,
)


def own(uri):
    u = urlsplit(uri or "about:blank")
    return u.scheme in ("about", "blob") or (u.scheme, u.netloc) == (home.scheme, home.netloc)


def outside(uri):
    """Other addresses go to the usual browser."""
    if urlsplit(uri or "").scheme in ("http", "https", "mailto"):
        Gio.AppInfo.launch_default_for_uri_async(uri, None, None, None)


def top(view):
    w = view.get_toplevel()
    return w if isinstance(w, Gtk.Window) else main


def tell(parent, title, text):
    d = Gtk.MessageDialog(transient_for=parent, modal=True, message_type=Gtk.MessageType.ERROR, buttons=Gtk.ButtonsType.OK, text=title)
    d.format_secondary_text(text)
    d.connect("response", lambda d, r: d.destroy())
    d.show()


def decide(view, decision, kind):
    if kind == WebKit2.PolicyDecisionType.RESPONSE:
        how = decision.get_response().get_http_headers()
        how = how and how.get_one("Content-Disposition") or ""
        if how.startswith("attachment") or not decision.is_mime_type_supported():
            decision.download()
            return True
        return False
    uri = decision.get_navigation_action().get_request().get_uri()
    if own(uri):
        return False
    decision.ignore()
    if decision.get_navigation_action().is_user_gesture():
        outside(uri)
    return True


def another(view, action):
    uri = action.get_request().get_uri()
    if not own(uri):
        outside(uri)
        return None
    w, v = build(900, 760, view)
    v.connect("ready-to-show", lambda v: w.show_all())
    return v


def keys(w, e, view):
    if not e.state & Gdk.ModifierType.CONTROL_MASK:
        if e.keyval == Gdk.KEY_F5:
            view.reload()
            return True
        return False
    k = Gdk.keyval_name(e.keyval)
    if k in ("plus", "equal", "KP_Add"):
        view.set_zoom_level(min(view.get_zoom_level() * 1.1, 3))
    elif k in ("minus", "KP_Subtract"):
        view.set_zoom_level(max(view.get_zoom_level() / 1.1, 0.5))
    elif k in ("0", "KP_0"):
        view.set_zoom_level(1)
    elif k == "r":
        view.reload()
    elif k == "p":
        WebKit2.PrintOperation.new(view).run_dialog(w)
    elif k in ("w", "q"):
        w.close()
    else:
        return False
    return True


def build(width, height, related=None):
    if related:
        view = WebKit2.WebView.new_with_related_view(related)
    else:
        sound = WebKit2.WebsitePolicies(autoplay=WebKit2.AutoplayPolicy.ALLOW)  # the ID reminder's beep
        view = WebKit2.WebView(web_context=context, website_policies=sound)
    view.set_settings(settings)
    w = Gtk.Window(title=NAME)
    w.set_default_size(width, height)
    w.add(view)
    view.connect("decide-policy", decide)
    view.connect("create", another)
    view.connect("close", lambda v: w.destroy())
    view.connect("permission-request", lambda v, r: (r.allow() if isinstance(r, WebKit2.GeolocationPermissionRequest) and own(v.get_uri()) else r.deny()) or True)
    view.connect("notify::title", lambda v, p: w.set_title(v.get_title() or NAME))
    view.connect("web-process-terminated", lambda v, why: v.reload())
    view.connect("context-menu", lambda v, menu, e, hit: not (hit.context_is_editable() or hit.context_is_selection()))
    w.connect("key-press-event", keys, view)
    return w, view


def save(context, download):
    """Saving a file asks where."""
    chosen = []

    def where(d, name):
        box = Gtk.FileChooserNative.new("Save", main, Gtk.FileChooserAction.SAVE, None, None)
        box.set_do_overwrite_confirmation(True)
        box.set_current_folder(GLib.get_user_special_dir(GLib.UserDirectory.DIRECTORY_DOWNLOAD) or GLib.get_home_dir())
        box.set_current_name(name or "file")
        if box.run() == Gtk.ResponseType.ACCEPT:
            chosen.append(box.get_filename())
            d.set_allow_overwrite(True)
            d.set_destination(box.get_uri())
        else:
            d.cancel()
        box.destroy()
        return True

    download.connect("decide-destination", where)
    download.connect("failed", lambda d, e: chosen and tell(main, "The file was not saved", e.message))


context.connect("download-started", save)
main, page = build(1240, 820)
main.connect("destroy", lambda w: Gtk.main_quit())
state = {"small": False}
main.connect("window-state-event", lambda w, e: state.update(small=bool(e.new_window_state & Gdk.WindowState.ICONIFIED)))


def clock():
    """Keeps the ID reminder on time while the window is minimized."""
    if state["small"]:
        page.evaluate_javascript("window.tick && tick(); 0", -1, None, None, None, None)
    return True


def front():
    main.deiconify()
    main.present_with_time(Gtk.get_current_event_time() or Gdk.CURRENT_TIME)
    return True


GLib.timeout_add_seconds(1, clock)
# Not SIGUSR1: WebKit's JavaScript engine stops its threads with that one, and
# taking it freezes this window the first time the engine cleans its memory.
GLib.unix_signal_add(GLib.PRIORITY_DEFAULT, signal.SIGUSR2, front)
GLib.unix_signal_add(GLib.PRIORITY_DEFAULT, signal.SIGTERM, lambda: Gtk.main_quit())
main.show_all()
page.load_uri(URL)
Gtk.main()

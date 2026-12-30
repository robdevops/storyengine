package org.robstevens.campfire;

import android.Manifest;
import android.app.NotificationManager;
import android.content.Intent;
import android.os.Build;
import com.getcapacitor.JSArray;
import com.getcapacitor.JSObject;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.CapacitorPlugin;
import com.getcapacitor.annotation.Permission;

/**
 * The page's side of the notifications (app.js): the permission, and the list NoteReceiver goes through.
 */
@CapacitorPlugin(name = "Notes", permissions = @Permission(alias = "display", strings = { Manifest.permission.POST_NOTIFICATIONS }))
public class Notes extends Plugin {
    static final String CHAT = "chat";

    // A notification tapped, also when that started the app: its chat, kept until the page asks for it.
    @Override
    protected void handleOnNewIntent(Intent in) {
        if (!in.hasExtra(CHAT) || (in.getFlags() & Intent.FLAG_ACTIVITY_LAUNCHED_FROM_HISTORY) != 0) return;
        notifyListeners("opened", new JSObject().put(CHAT, in.getStringExtra(CHAT)), true);
        in.removeExtra(CHAT); // so that the screen made anew, as for another font size, doesn't open it again
    }

    @PluginMethod
    public void set(PluginCall call) {
        NoteReceiver.set(getContext(), call.getArray("list", new JSArray()), call.getBoolean("keep", false));
        call.resolve();
    }

    // Before Android 13 there is nothing to ask: they are on, or turned off in the phone's settings.
    private boolean old(PluginCall call) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) return false;
        boolean on = getContext().getSystemService(NotificationManager.class).areNotificationsEnabled();
        call.resolve(new JSObject().put("display", on ? "granted" : "denied"));
        return true;
    }

    @Override
    @PluginMethod
    public void checkPermissions(PluginCall call) {
        if (!old(call)) super.checkPermissions(call);
    }

    @Override
    @PluginMethod
    public void requestPermissions(PluginCall call) {
        if (!old(call)) super.requestPermissions(call);
    }
}

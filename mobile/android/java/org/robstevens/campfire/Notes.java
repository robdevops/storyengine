package org.robstevens.campfire;

import android.Manifest;
import android.app.Activity;
import android.app.NotificationManager;
import android.content.Intent;
import android.os.Build;
import androidx.activity.result.ActivityResult;
import com.getcapacitor.JSArray;
import com.getcapacitor.JSObject;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.ActivityCallback;
import com.getcapacitor.annotation.CapacitorPlugin;
import com.getcapacitor.annotation.Permission;
import java.io.IOException;
import java.io.OutputStream;
import java.nio.charset.StandardCharsets;

/**
 * The page's side of the notifications (app.js): the permission, and the list NoteReceiver goes through. And
 * the saving of a tester's notes as a file.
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

    // A text saved as a file, where the reader picks: resolved also when they pick nowhere.
    @PluginMethod
    public void save(PluginCall call) {
        Intent in = new Intent(Intent.ACTION_CREATE_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType("application/json");
        startActivityForResult(call, in.putExtra(Intent.EXTRA_TITLE, call.getString("name", "notes.json")), "saved");
    }

    @ActivityCallback
    private void saved(PluginCall call, ActivityResult result) {
        if (call == null) return;
        Intent in = result.getData();
        if (result.getResultCode() != Activity.RESULT_OK || in == null || in.getData() == null) {
            call.resolve();
            return;
        }
        // "wt": a longer file saved over is emptied first, which "w" doesn't promise since Android 10
        try (OutputStream out = getContext().getContentResolver().openOutputStream(in.getData(), "wt")) {
            out.write(call.getString("text", "").getBytes(StandardCharsets.UTF_8));
            call.resolve();
        } catch (IOException | RuntimeException e) {
            call.reject("The file couldn't be saved.");
        }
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

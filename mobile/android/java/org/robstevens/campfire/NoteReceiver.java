package org.robstevens.campfire;

import android.app.AlarmManager;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.util.Base64;
import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

/**
 * Shows the notifications of a list, {at, title, body, chat, loud} in order of time, each when it is due, also with the app closed
 * or the phone restarted. All have one id, so each takes the place of the one before.
 * They have the picture of their story, if it has one, beside the words.
 * One that isn't loud makes no sound: Android keeps that with the channel, so there are two.
 */
public class NoteReceiver extends BroadcastReceiver {
    private static final String LIST = "list";
    private static final String PIC = "pic";
    private static final int ID = 1;

    // keep: the one shown stays until the list's next takes its place.
    // pic: the story's picture, a data address, or "".
    static synchronized void set(Context c, JSONArray list, boolean keep, String pic) {
        kept(c).edit().putString(PIC, pic).commit();
        if (!keep) c.getSystemService(NotificationManager.class).cancel(ID);
        next(c, list);
    }

    @Override
    public void onReceive(Context c, Intent in) {
        synchronized (NoteReceiver.class) {
            try {
                next(c, new JSONArray(kept(c).getString(LIST, "[]")));
            } catch (JSONException e) {
                plan(c, new JSONArray());
            }
        }
    }

    // Shows the last of those due by now, and plans the rest.
    private static void next(Context c, JSONArray list) {
        JSONObject due = null;
        while (list.length() > 0 && list.optJSONObject(0).optLong("at") <= System.currentTimeMillis()) due = (JSONObject) list.remove(0);
        if (due != null) show(c, due);
        plan(c, list);
    }

    private static SharedPreferences kept(Context c) {
        return c.getSharedPreferences("notes", Context.MODE_PRIVATE);
    }

    // Keeps the list, and wakes the receiver when its first is due.
    private static void plan(Context c, JSONArray list) {
        kept(c).edit().putString(LIST, list.toString()).commit();
        AlarmManager alarms = c.getSystemService(AlarmManager.class);
        PendingIntent wake = PendingIntent.getBroadcast(c, 0, new Intent(c, NoteReceiver.class), PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
        alarms.cancel(wake);
        if (list.length() == 0) return;
        // (an exact alarm needs a permission that stores give only to clocks and calendars: this one can come late, but never early)
        alarms.setAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, list.optJSONObject(0).optLong("at"), wake);
    }

    // The story's picture; null for none, or one that can't be read.
    private static Bitmap picture(Context c) {
        String pic = kept(c).getString(PIC, "");
        try {
            byte[] b = Base64.decode(pic.substring(pic.indexOf(",") + 1), Base64.DEFAULT);
            return BitmapFactory.decodeByteArray(b, 0, b.length);
        } catch (IllegalArgumentException e) {
            return null;
        }
    }

    private static void show(Context c, JSONObject n) {
        NotificationManager notes = c.getSystemService(NotificationManager.class);
        boolean loud = n.optBoolean("loud");
        NotificationChannel channel = new NotificationChannel(loud ? "messages" : "quiet", c.getString(loud ? R.string.messages : R.string.quiet), NotificationManager.IMPORTANCE_HIGH);
        if (!loud) channel.setSound(null, null);
        notes.createNotificationChannel(channel);
        Intent open = new Intent(c, MainActivity.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK).putExtra(Notes.CHAT, n.optString("chat"));
        String body = n.optString("body");
        notes.notify(ID, new Notification.Builder(c, channel.getId()).setSmallIcon(R.drawable.flame).setColor(c.getColor(R.color.ember)).setLargeIcon(picture(c))
            .setContentTitle(n.optString("title")).setContentText(body).setStyle(new Notification.BigTextStyle().bigText(body))
            .setContentIntent(PendingIntent.getActivity(c, 0, open, PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE)).setAutoCancel(true).build());
    }
}

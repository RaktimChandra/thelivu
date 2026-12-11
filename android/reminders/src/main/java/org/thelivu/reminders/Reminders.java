package org.thelivu.reminders;

import android.app.AlarmManager;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.os.Build;

import java.util.Calendar;

/**
 * The reminder's state and scheduling, shared by the plugin and the receivers.
 * Stored in the app's private preferences: the time, the two lines of text (in the
 * patient's language, set by the app) and the last day a session was done. Nothing
 * about the patient is in the notification beyond "time for today's session".
 */
final class Reminders {
    static final String PREFS = "thelivu_reminders";
    static final String CHANNEL = "daily_reminder";
    static final int REQUEST = 4101;

    private Reminders() {}

    static SharedPreferences prefs(Context c) {
        return c.getSharedPreferences(PREFS, Context.MODE_PRIVATE);
    }

    static String today() {
        Calendar now = Calendar.getInstance();
        return String.format(java.util.Locale.ROOT, "%04d-%02d-%02d",
                now.get(Calendar.YEAR), now.get(Calendar.MONTH) + 1, now.get(Calendar.DAY_OF_MONTH));
    }

    static void ensureChannel(Context c, String name) {
        if (Build.VERSION.SDK_INT < 26) return;
        NotificationManager nm = c.getSystemService(NotificationManager.class);
        NotificationChannel ch = new NotificationChannel(CHANNEL, name, NotificationManager.IMPORTANCE_DEFAULT);
        ch.setDescription(name);
        nm.createNotificationChannel(ch);
    }

    private static PendingIntent alarmIntent(Context c) {
        Intent i = new Intent(c, ReminderReceiver.class);
        return PendingIntent.getBroadcast(c, REQUEST, i, PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
    }

    /** Next time the reminder should fire: today at hour:minute, or tomorrow if that has passed. */
    static long nextAt(int hour, int minute, long nowMillis) {
        Calendar at = Calendar.getInstance();
        at.setTimeInMillis(nowMillis);
        at.set(Calendar.HOUR_OF_DAY, hour);
        at.set(Calendar.MINUTE, minute);
        at.set(Calendar.SECOND, 0);
        at.set(Calendar.MILLISECOND, 0);
        if (at.getTimeInMillis() <= nowMillis) at.add(Calendar.DAY_OF_MONTH, 1);
        return at.getTimeInMillis();
    }

    /**
     * Sets the daily alarm from the stored settings, or removes it when off. An
     * inexact daily alarm: Android may shift it by some minutes to save battery,
     * which is fine for a reminder and needs no "exact alarm" permission.
     */
    static void apply(Context c) {
        SharedPreferences p = prefs(c);
        AlarmManager am = (AlarmManager) c.getSystemService(Context.ALARM_SERVICE);
        am.cancel(alarmIntent(c));
        if (!p.getBoolean("on", false)) return;
        long first = nextAt(p.getInt("hour", 18), p.getInt("minute", 0), System.currentTimeMillis());
        am.setInexactRepeating(AlarmManager.RTC_WAKEUP, first, AlarmManager.INTERVAL_DAY, alarmIntent(c));
    }
}

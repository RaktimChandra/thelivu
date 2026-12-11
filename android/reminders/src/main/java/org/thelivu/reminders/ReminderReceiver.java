package org.thelivu.reminders;

import android.app.Notification;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.SharedPreferences;
import android.os.Build;

/** Shows the daily reminder, unless today's session is already done. */
public class ReminderReceiver extends BroadcastReceiver {
    static final int NOTIFICATION_ID = 4102;

    @Override
    public void onReceive(Context c, Intent intent) {
        SharedPreferences p = Reminders.prefs(c);
        if (!p.getBoolean("on", false) || Reminders.today().equals(p.getString("done_day", ""))) return;
        Reminders.ensureChannel(c, p.getString("channel", "Daily reminder"));
        Intent open = c.getPackageManager().getLaunchIntentForPackage(c.getPackageName());
        PendingIntent tap = open == null ? null
                : PendingIntent.getActivity(c, 0, open, PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
        Notification.Builder b = Build.VERSION.SDK_INT >= 26
                ? new Notification.Builder(c, Reminders.CHANNEL) : new Notification.Builder(c);
        b.setSmallIcon(c.getApplicationInfo().icon)
                .setContentTitle(p.getString("title", "Thelivu"))
                .setContentText(p.getString("body", "Time for today's session."))
                .setAutoCancel(true);
        if (tap != null) b.setContentIntent(tap);
        NotificationManager nm = (NotificationManager) c.getSystemService(Context.NOTIFICATION_SERVICE);
        try {
            nm.notify(NOTIFICATION_ID, b.build());
        } catch (SecurityException ignored) {
            // The patient turned notifications off for the app: nothing to show.
        }
    }
}

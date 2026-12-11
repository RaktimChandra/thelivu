package org.thelivu.reminders;

import android.Manifest;
import android.app.Activity;
import android.app.NotificationManager;
import android.content.Context;
import android.content.Intent;
import android.os.PowerManager;
import android.provider.Settings;
import android.content.pm.PackageManager;
import android.os.Build;

import org.godotengine.godot.Godot;
import org.godotengine.godot.plugin.GodotPlugin;
import org.godotengine.godot.plugin.UsedByGodot;

/**
 * Godot singleton "ThelivuReminders", used by core/services/reminders.gd. Method
 * names here must match the GDScript calls exactly.
 */
public class ThelivuReminders extends GodotPlugin {
    public ThelivuReminders(Godot godot) {
        super(godot);
    }

    @Override
    public String getPluginName() {
        return "ThelivuReminders";
    }

    private Context ctx() {
        Activity a = getActivity();
        return a != null ? a.getApplicationContext() : null;
    }

    /** Turns the daily reminder on at hour:minute (phone's time zone) with the given text, or off. */
    @UsedByGodot
    public boolean configure(boolean on, int hour, int minute, String title, String body, String channel) {
        Context c = ctx();
        if (c == null || hour < 0 || hour > 23 || minute < 0 || minute > 59) return false;
        Reminders.prefs(c).edit().putBoolean("on", on).putInt("hour", hour).putInt("minute", minute)
                .putString("title", title).putString("body", body).putString("channel", channel).apply();
        Reminders.ensureChannel(c, channel);
        Reminders.apply(c);
        return true;
    }

    /** Today's session is done: no reminder today. */
    @UsedByGodot
    public void markDoneToday() {
        Context c = ctx();
        if (c != null) Reminders.prefs(c).edit().putString("done_day", Reminders.today()).apply();
    }

    /** Whether Android will show the app's notifications at all. */
    @UsedByGodot
    public boolean notificationsAllowed() {
        Context c = ctx();
        if (c == null) return false;
        if (Build.VERSION.SDK_INT >= 33
                && c.checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            return false;
        }
        NotificationManager nm = (NotificationManager) c.getSystemService(Context.NOTIFICATION_SERVICE);
        return nm.areNotificationsEnabled();
    }

    /** Asks for notification permission (Android 13+). Call only after the patient turns reminders on. */
    @UsedByGodot
    public void requestPermission() {
        Activity a = getActivity();
        if (a != null && Build.VERSION.SDK_INT >= 33) {
            a.requestPermissions(new String[] {Manifest.permission.POST_NOTIFICATIONS}, 4103);
        }
    }

    /**
     * Whether Android's battery saver leaves the app alone (GAP G-008). Phone makers
     * such as Xiaomi, Vivo, Oppo and Realme stop alarms of apps that are "optimised".
     */
    @UsedByGodot
    public boolean batteryUnrestricted() {
        Context c = ctx();
        if (c == null) return true;
        PowerManager pm = (PowerManager) c.getSystemService(Context.POWER_SERVICE);
        return pm == null || pm.isIgnoringBatteryOptimizations(c.getPackageName());
    }

    /** Opens the phone's battery-optimisation list, where the patient can exempt Thelivu. */
    @UsedByGodot
    public boolean openBatterySettings() {
        Activity a = getActivity();
        if (a == null) return false;
        try {
            a.startActivity(new Intent(Settings.ACTION_IGNORE_BATTERY_OPTIMIZATION_SETTINGS));
            return true;
        } catch (RuntimeException e) {
            try {
                a.startActivity(new Intent(Settings.ACTION_SETTINGS));
                return true;
            } catch (RuntimeException ignored) {
                return false;
            }
        }
    }
}

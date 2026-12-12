package com.wails.app;

import android.app.Activity;
import android.content.Intent;
import android.provider.Settings;
import android.util.Log;
import android.webkit.JavascriptInterface;

/**
 * Lets the screen open this app's notification settings in Android ("Androidの設定を開く" in the settings' notification
 * section, #293). Android 13+ does not ask for the permission again after it was denied twice, so the app cannot ask
 * again by itself. Coming back passes MainActivity.onResume, which hands the new state to Go (PushSetup.deliverState).
 *
 * Exposed to the page as window.learningTreePush. The page is the app's own assets only.
 */
final class PushSettingsBridge {
    private static final String TAG = "PushSettingsBridge";
    /** Name of the object in the page (mobile/frontend/src/screens/settings/notify-settings.ts). */
    static final String NAME = "learningTreePush";

    private final Activity activity;

    PushSettingsBridge(Activity activity) {
        this.activity = activity;
    }

    /** Opens this app's notification settings. Called from the page's JavaScript thread. */
    @JavascriptInterface
    public void openNotificationSettings() {
        activity.runOnUiThread(() -> {
            try {
                // ACTION_APP_NOTIFICATION_SETTINGS exists from Android 8.0 (API 26). Below it, the app's details page
                // holds the notification switch.
                Intent intent;
                if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.O) {
                    intent = new Intent(Settings.ACTION_APP_NOTIFICATION_SETTINGS)
                        .putExtra(Settings.EXTRA_APP_PACKAGE, activity.getPackageName());
                } else {
                    intent = new Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS,
                        android.net.Uri.fromParts("package", activity.getPackageName(), null));
                }
                activity.startActivity(intent);
            } catch (Exception e) {
                Log.w(TAG, "opening the notification settings failed", e);
            }
        });
    }
}

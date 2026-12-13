package com.wails.app;

import android.Manifest;
import android.app.Activity;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.os.Build;
import android.os.Bundle;
import android.util.Log;

import androidx.core.app.NotificationManagerCompat;

import com.google.firebase.messaging.FirebaseMessaging;

import org.json.JSONException;
import org.json.JSONObject;

import java.util.regex.Pattern;

/**
 * Sets up receiving notifications through FCM (docs/detailed/app/features.md, "スマホアプリを作って入れ、公開ページを配る" step 4):
 * creates the notification channel "creation_high", asks for the notification permission on Android 13+, and hands the FCM
 * token to Go as the "push_token" event ({"token": "…"}). Go registers it with the relay ("知らせの受け取りを登録する").
 *
 * The token is fetched on every launch, so a token that Go could not send (no network, relay not answering) is sent
 * again on the next launch. PushService.onNewToken hands a changed token to Go while the app is open.
 *
 * A notification ("完了と失敗をスマホに知らせる") carries data.kind and data.request_id (ops interfaces.md IF004). Tapping it
 * opens the queue with that request (app interfaces.md IF032 request_id): MainActivity reads request_id from the intent
 * extras and loads the queue's address (openedFragment: the request's sheet for a failure, the queue for done). PushService
 * shows every notification, also while the app is in the background or closed, and bundles them in GROUP_CREATION; tapping
 * the bundle opens the queue's list.
 */
public final class PushSetup {
    private static final String TAG = "PushSetup";
    /** Event name Go listens to (mobile/internal/adapter/wails/push.go). */
    static final String EVENT_PUSH_TOKEN = "push_token";
    /**
     * Channel the notifications are shown on (features.md "完了と失敗をスマホに知らせる" step 2), with IMPORTANCE_HIGH so a
     * notification pops up on top of the screen (heads-up). The relay sends no channel_id: the manifest's
     * default_notification_channel_id names this channel for the notifications Android shows itself.
     */
    static final String CHANNEL_CREATION = "creation_high";
    /**
     * The channel of the versions before #297, with IMPORTANCE_DEFAULT (no heads-up). Android lets an app lower a
     * channel's importance but never raise it, so the channel got a new id and the old one is deleted.
     */
    private static final String CHANNEL_CREATION_OLD = "creation";
    /** Event name for a notification that arrived or was tapped ({"kind", "title", "request_id"}). The screen refetches the queue. */
    static final String EVENT_PUSH_RECEIVED = "push_received";
    /** Keys of the notification's data (ops interfaces.md IF004), also used as the intent extras when it is tapped. */
    static final String EXTRA_KIND = "kind";
    static final String EXTRA_REQUEST_ID = "request_id";
    /** Extra PushService adds: the request's title (the notification body). Android's own notifications do not carry it. */
    static final String EXTRA_TITLE = "title";
    /** The kind of a notification for a request that was completed (ops interfaces.md IF004 data.kind). */
    static final String KIND_DONE = "done";
    /**
     * The group the notifications are bundled in (#317). Android bundles 2 or more notifications of an app without a group
     * itself, and tapping that bundle starts the app without saying where to go. The app's own bundle has a summary
     * whose intent carries ACTION_OPEN_QUEUE.
     */
    static final String GROUP_CREATION = "creation";
    /** Action of the intent the bundle's summary opens MainActivity with: the queue's list opens. */
    static final String ACTION_OPEN_QUEUE = "tokyo.yukihi.learningtree.OPEN_QUEUE";
    private static final String FRAGMENT_QUEUE = "#/queue";
    // MainActivity is exported, so any app can start it with extras. Only a UUID goes into the screen's address.
    private static final Pattern UUID = Pattern.compile(
        "^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$");
    private static final int NOTIFICATION_PERMISSION_REQUEST = 7020;
    /**
     * Event name for whether this device can receive notifications ({"permitted", "token_failed"}). Go keeps the latest
     * value for the settings' notification section (#293). Sent on every resume (the permission dialog and Android's
     * settings both return through onResume) and when fetching the FCM token finished.
     */
    static final String EVENT_PUSH_STATE = "push_state";

    // Whether fetching the FCM token failed on this launch (no Google Play services, for example). False until it fails.
    private static boolean tokenFailed;

    // The bridge of the open activity, or null when the app has no activity (PushService may run without one).
    private static WailsBridge bridge;

    private PushSetup() {}

    /** Called from MainActivity.onCreate after the bridge is initialized. */
    static synchronized void start(Activity activity, WailsBridge activityBridge) {
        bridge = activityBridge;
        createChannel(activity);
        requestPermission(activity);
        // From Android 10 the SDK lets Google Play services show notifications on the app's behalf unless the app turns
        // it off (ProxyNotificationInitializer: on when the manifest says nothing). Those would skip
        // PushService.handleIntent and be bundled by Android again (#317). The setting is kept by the device, so it is
        // set on every launch, which also covers devices that had it on.
        FirebaseMessaging.getInstance().setNotificationDelegationEnabled(false);
        FirebaseMessaging.getInstance().getToken().addOnCompleteListener(task -> {
            if (!task.isSuccessful()) {
                Log.w(TAG, "fetching the FCM token failed", task.getException());
                setTokenFailed(activity, true);
                return;
            }
            setTokenFailed(activity, false);
            deliverToken(task.getResult());
        });
    }

    /** Called from MainActivity.onDestroy, before the bridge shuts down. */
    static synchronized void stop(WailsBridge activityBridge) {
        if (bridge == activityBridge) {
            bridge = null;
        }
    }

    private static synchronized void setTokenFailed(Context context, boolean failed) {
        tokenFailed = failed;
        deliverState(context);
    }

    /**
     * Hands Go (and the screen) whether this device can receive notifications: the notification permission is granted
     * and the channel "creation_high" is not turned off, and whether fetching the FCM token failed. Called from
     * MainActivity.onResume and when fetching the token finished. Without an open activity nothing is sent.
     */
    static synchronized void deliverState(Context context) {
        if (bridge == null) {
            return;
        }
        boolean permitted = notificationsPermitted(context);
        try {
            bridge.emitEvent(EVENT_PUSH_STATE,
                new JSONObject().put("permitted", permitted).put("token_failed", tokenFailed).toString());
            Log.i(TAG, "push state: permitted=" + permitted + " token_failed=" + tokenFailed);
        } catch (JSONException e) {
            Log.w(TAG, "encoding the push state failed", e);
        }
    }

    /**
     * Whether a notification on the channel "creation_high" would be shown. areNotificationsEnabled covers the runtime
     * permission (Android 13+) and turning off all notifications of the app in Android's settings (all versions).
     */
    static boolean notificationsPermitted(Context context) {
        if (!NotificationManagerCompat.from(context).areNotificationsEnabled()) {
            return false;
        }
        // Channels exist from Android 8.0 (API 26). The user can turn off the channel alone in Android's settings.
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) {
            return true;
        }
        NotificationChannel channel =
            context.getSystemService(NotificationManager.class).getNotificationChannel(CHANNEL_CREATION);
        return channel != null && channel.getImportance() != NotificationManager.IMPORTANCE_NONE;
    }

    /** Hands the token to Go. Without an open activity the token is dropped and sent on the next launch. */
    static synchronized void deliverToken(String token) {
        if (bridge == null || token == null) {
            return;
        }
        try {
            bridge.emitEvent(EVENT_PUSH_TOKEN, new JSONObject().put("token", token).toString());
            // The token itself is not logged
            Log.i(TAG, "handed the FCM token to Go");
        } catch (JSONException e) {
            Log.w(TAG, "encoding the FCM token failed", e);
        }
    }

    /**
     * Hands a notification to Go and the screen as push_received. Without an open activity it is dropped: the screen
     * reads the queue again when it opens.
     */
    static synchronized void deliverReceived(String kind, String title, String requestId) {
        if (bridge == null) {
            return;
        }
        try {
            JSONObject o = new JSONObject()
                .put(EXTRA_KIND, kind == null ? "" : kind)
                .put(EXTRA_TITLE, title == null ? "" : title)
                .put(EXTRA_REQUEST_ID, requestId == null ? "" : requestId);
            bridge.emitEvent(EVENT_PUSH_RECEIVED, o.toString());
        } catch (JSONException e) {
            Log.w(TAG, "encoding the notification failed", e);
        }
    }

    /**
     * Returns the screen's address (hash history, mobile/frontend/src/main.tsx) to open when the intent comes from tapping
     * a notification or the bundle of them, or null. The intent is read once: the request id and the bundle's action are
     * removed, and an activity recreated from saved state or opened again from the recent apps does not jump to the queue
     * again.
     */
    static String openedFragment(Intent intent, Bundle savedInstanceState) {
        if (intent == null || savedInstanceState != null
                || (intent.getFlags() & Intent.FLAG_ACTIVITY_LAUNCHED_FROM_HISTORY) != 0) {
            return null;
        }
        // The bundle may hold done and failed requests, so it opens the queue's list (#317)
        if (ACTION_OPEN_QUEUE.equals(intent.getAction())) {
            intent.setAction(null);
            return FRAGMENT_QUEUE;
        }
        String requestId = intent.getStringExtra(EXTRA_REQUEST_ID);
        intent.removeExtra(EXTRA_REQUEST_ID);
        if (requestId == null || !UUID.matcher(requestId).matches()) {
            return null;
        }
        // A failed request stays in the queue, so its sheet opens. A done request is not in the queue, so only the queue
        // opens (人が決めた (2026-12-12, https://github.com/yukihito-jokyu/learning-tree/issues/83#issuecomment-7649355369)).
        if (KIND_DONE.equals(intent.getStringExtra(EXTRA_KIND))) return FRAGMENT_QUEUE;
        return FRAGMENT_QUEUE + "?requestId=" + requestId;
    }

    /**
     * Creates the channel "creation_high" and deletes the old channel "creation" (#297). A user who turned the old channel
     * off gets the new one turned off too. Creating a channel that exists changes nothing, so this runs on every launch
     * and in PushService.onCreate, which also covers a notification arriving before the app is opened after an update.
     */
    static void createChannel(Context context) {
        // Channels exist from Android 8.0 (API 26). minSdk is 24, where notifications need no channel.
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) {
            return;
        }
        NotificationManager manager = context.getSystemService(NotificationManager.class);
        NotificationChannel old = manager.getNotificationChannel(CHANNEL_CREATION_OLD);
        boolean oldOff = old != null && old.getImportance() == NotificationManager.IMPORTANCE_NONE;
        if (old != null) {
            manager.deleteNotificationChannel(CHANNEL_CREATION_OLD);
        }
        String name = context.getString(R.string.push_channel_creation);
        manager.createNotificationChannel(
            new NotificationChannel(CHANNEL_CREATION, name, NotificationManager.IMPORTANCE_HIGH));
        // Turn it off by lowering the channel just created. A channel created off would remember "off" as its original
        // importance, and turning it back on in Android's settings would give it IMPORTANCE_LOW (no heads-up)
        if (oldOff) {
            manager.createNotificationChannel(
                new NotificationChannel(CHANNEL_CREATION, name, NotificationManager.IMPORTANCE_NONE));
        }
    }

    private static void requestPermission(Activity activity) {
        // POST_NOTIFICATIONS is a runtime permission from Android 13 (API 33).
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) {
            return;
        }
        if (activity.checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED) {
            return;
        }
        activity.requestPermissions(new String[] {Manifest.permission.POST_NOTIFICATIONS}, NOTIFICATION_PERMISSION_REQUEST);
    }
}

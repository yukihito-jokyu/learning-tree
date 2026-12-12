package com.wails.app;

import android.Manifest;
import android.app.Activity;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.content.Context;
import android.content.pm.PackageManager;
import android.os.Build;
import android.util.Log;

import com.google.firebase.messaging.FirebaseMessaging;

import org.json.JSONException;
import org.json.JSONObject;

/**
 * Sets up receiving notifications through FCM (docs/detailed/app/features.md, "スマホアプリを作って入れ、公開ページを配る" step 4):
 * creates the notification channel "creation", asks for the notification permission on Android 13+, and hands the FCM
 * token to Go as the "push_token" event ({"token": "…"}). Go registers it with the relay ("知らせの受け取りを登録する").
 *
 * The token is fetched on every launch, so a token that Go could not send (no network, relay not answering) is sent
 * again on the next launch. PushService.onNewToken hands a changed token to Go while the app is open.
 */
public final class PushSetup {
    private static final String TAG = "PushSetup";
    /** Event name Go listens to (mobile/internal/adapter/wails/push.go). */
    static final String EVENT_PUSH_TOKEN = "push_token";
    /** Channel the relay sends to (features.md "完了と失敗をスマホに知らせる" step 2). */
    static final String CHANNEL_CREATION = "creation";
    private static final int NOTIFICATION_PERMISSION_REQUEST = 7020;

    // The bridge of the open activity, or null when the app has no activity (PushService may run without one).
    private static WailsBridge bridge;

    private PushSetup() {}

    /** Called from MainActivity.onCreate after the bridge is initialized. */
    static synchronized void start(Activity activity, WailsBridge activityBridge) {
        bridge = activityBridge;
        createChannel(activity);
        requestPermission(activity);
        FirebaseMessaging.getInstance().getToken().addOnCompleteListener(task -> {
            if (!task.isSuccessful()) {
                Log.w(TAG, "fetching the FCM token failed", task.getException());
                return;
            }
            deliverToken(task.getResult());
        });
    }

    /** Called from MainActivity.onDestroy, before the bridge shuts down. */
    static synchronized void stop(WailsBridge activityBridge) {
        if (bridge == activityBridge) {
            bridge = null;
        }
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

    private static void createChannel(Context context) {
        // Channels exist from Android 8.0 (API 26). minSdk is 24, where notifications need no channel.
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) {
            return;
        }
        NotificationChannel channel = new NotificationChannel(
            CHANNEL_CREATION, context.getString(R.string.push_channel_creation), NotificationManager.IMPORTANCE_DEFAULT);
        context.getSystemService(NotificationManager.class).createNotificationChannel(channel);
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

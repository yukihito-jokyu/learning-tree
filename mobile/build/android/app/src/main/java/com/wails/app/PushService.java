package com.wails.app;

import android.Manifest;
import android.app.PendingIntent;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.os.Build;

import androidx.annotation.NonNull;
import androidx.core.app.NotificationCompat;
import androidx.core.app.NotificationManagerCompat;

import com.google.firebase.messaging.FirebaseMessagingService;
import com.google.firebase.messaging.RemoteMessage;

import java.util.Map;

/**
 * Receives FCM events. The relay sends a notification message (features.md "完了と失敗をスマホに知らせる"). While the app
 * is in the background or closed, the FCM SDK would show it itself, without a group, and Android bundles 2 or more of
 * them into a bundle whose tap does not open the queue (#317). handleIntent hands every notification message to
 * onMessageReceived instead, which shows it on the channel "creation_high" in the group PushSetup.GROUP_CREATION with a
 * summary that opens the queue, and hands it to Go and the screen as push_received.
 */
public class PushService extends FirebaseMessagingService {
    // Keys of the intent FCM delivers a message with. "gcm.n.e" = "1" marks a notification message (the SDK's
    // NotificationParams.isNotification, firebase-messaging 26.0.2). The SDK reads every "gcm.n." key and falls back to
    // the older prefix "gcm.notification." (NotificationParams.normalizePrefix), so both are read here. Without the mark
    // the SDK hands the message to onMessageReceived, with the notification's title and body left in these keys.
    private static final String KEY_NOTIFICATION = "gcm.n.";
    private static final String KEY_NOTIFICATION_OLD = "gcm.notification.";
    private static final String KEY_MARK = "e";
    private static final String KEY_TITLE = "title";
    private static final String KEY_BODY = "body";
    // Data keys the title and body are moved to, so RemoteMessage.getData carries them (keys starting with "gcm." are left
    // out of it). The relay's data has only kind and request_id (ops interfaces.md IF004).
    private static final String DATA_TITLE = "notification_title";
    private static final String DATA_BODY = "notification_body";
    // Tag of the bundle's summary. A child's id is any int (request_id's hash), so the summary has its own tag.
    private static final String TAG_SUMMARY = "creation_summary";

    // Android shows a notification from inside this service. Creating the channel here puts the first notification after
    // an update on "creation_high" even when the app has not been opened since (PushSetup.createChannel).
    @Override
    public void onCreate() {
        super.onCreate();
        PushSetup.createChannel(this);
    }

    // The SDK still checks the message id for a duplicate and tells Google Play services the message was handled.
    @Override
    public void handleIntent(@NonNull Intent intent) {
        if ("1".equals(notificationKey(intent, KEY_MARK))) {
            intent.removeExtra(KEY_NOTIFICATION + KEY_MARK);
            intent.removeExtra(KEY_NOTIFICATION_OLD + KEY_MARK);
            intent.putExtra(DATA_TITLE, notificationKey(intent, KEY_TITLE));
            intent.putExtra(DATA_BODY, notificationKey(intent, KEY_BODY));
        }
        super.handleIntent(intent);
    }

    private static String notificationKey(Intent intent, String name) {
        String value = intent.getStringExtra(KEY_NOTIFICATION + name);
        return value != null ? value : intent.getStringExtra(KEY_NOTIFICATION_OLD + name);
    }

    @Override
    public void onNewToken(@NonNull String token) {
        PushSetup.deliverToken(token);
    }

    @Override
    public void onMessageReceived(@NonNull RemoteMessage message) {
        Map<String, String> data = message.getData();
        String kind = data.get(PushSetup.EXTRA_KIND);
        String requestId = data.get(PushSetup.EXTRA_REQUEST_ID);
        String title = data.get(DATA_TITLE);
        // The body is the request's title (features.md "完了と失敗をスマホに知らせる" step 2)
        String body = data.get(DATA_BODY);
        show(title, body, kind, requestId);
        PushSetup.deliverReceived(kind, body, requestId);
    }

    // Shows the notification: tapping it opens MainActivity with the extras (request_id, kind) and the request's title.
    // It joins the bundle, whose summary is posted again with it.
    private void show(String title, String body, String kind, String requestId) {
        // POST_NOTIFICATIONS is a runtime permission from Android 13 (API 33). Without it nothing is shown.
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU
                && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            return;
        }
        Intent intent = new Intent(this, MainActivity.class)
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            .putExtra(PushSetup.EXTRA_KIND, kind)
            .putExtra(PushSetup.EXTRA_REQUEST_ID, requestId)
            .putExtra(PushSetup.EXTRA_TITLE, body);
        // One notification and one PendingIntent per request, so a second notification does not replace the first one's
        // extras. A second notification for the same request replaces the first.
        int id = requestId == null ? 0 : requestId.hashCode();
        PendingIntent open = PendingIntent.getActivity(
            this, id, intent, PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
        NotificationCompat.Builder builder = new NotificationCompat.Builder(this, PushSetup.CHANNEL_CREATION)
            .setSmallIcon(R.drawable.ic_notification)
            .setContentTitle(title)
            .setContentText(body)
            .setAutoCancel(true)
            .setGroup(PushSetup.GROUP_CREATION)
            // Android 7.x has no channels: a high priority with sound or vibration makes the notification pop up on top
            // of the screen. From Android 8.0 the channel's importance decides it and these are ignored.
            .setPriority(NotificationCompat.PRIORITY_HIGH)
            .setDefaults(NotificationCompat.DEFAULT_ALL)
            .setContentIntent(open);
        NotificationManagerCompat manager = NotificationManagerCompat.from(this);
        manager.notify(id, builder.build());
        manager.notify(TAG_SUMMARY, 0, summary());
    }

    // The bundle's summary. Android shows it as the bundle's row once the group has 2 or more notifications, and removes
    // it with the last one. Tapping it opens the queue's list (PushSetup.openedFragment) and removes the bundle.
    private android.app.Notification summary() {
        // Its own action, so the PendingIntent is not the same as a child's (extras do not tell PendingIntents apart)
        Intent intent = new Intent(this, MainActivity.class)
            .setAction(PushSetup.ACTION_OPEN_QUEUE)
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        PendingIntent open = PendingIntent.getActivity(
            this, 0, intent, PendingIntent.FLAG_IMMUTABLE | PendingIntent.FLAG_UPDATE_CURRENT);
        return new NotificationCompat.Builder(this, PushSetup.CHANNEL_CREATION)
            .setSmallIcon(R.drawable.ic_notification)
            .setContentTitle(getString(R.string.push_summary_title))
            .setGroup(PushSetup.GROUP_CREATION)
            .setGroupSummary(true)
            // Only the new notification sounds and pops up, not the summary posted with it
            .setGroupAlertBehavior(NotificationCompat.GROUP_ALERT_CHILDREN)
            .setAutoCancel(true)
            .setContentIntent(open)
            .build();
    }
}

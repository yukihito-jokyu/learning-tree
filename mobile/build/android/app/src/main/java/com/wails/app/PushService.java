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
 * Receives FCM events. A notification message (the relay sends one, features.md "完了と失敗をスマホに知らせる") is shown by
 * Android itself while the app is in the background or closed, on the channel "creation_high" (the manifest's
 * default_notification_channel_id). While the app is open, Android calls onMessageReceived instead, and this service
 * shows the same notification and hands it to Go and the screen as push_received.
 */
public class PushService extends FirebaseMessagingService {
    // Android shows a background notification from inside this service. Creating the channel here puts the first
    // notification after an update on "creation_high" even when the app has not been opened since (PushSetup.createChannel).
    @Override
    public void onCreate() {
        super.onCreate();
        PushSetup.createChannel(this);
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
        RemoteMessage.Notification notification = message.getNotification();
        String title = notification == null ? null : notification.getTitle();
        // The body is the request's title (features.md "完了と失敗をスマホに知らせる" step 2)
        String body = notification == null ? null : notification.getBody();
        show(title, body, kind, requestId);
        PushSetup.deliverReceived(kind, body, requestId);
    }

    // Shows the notification like Android does for the app in the background: tapping it opens MainActivity with the
    // same extras (request_id, kind), plus the request's title.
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
            // Android 7.x has no channels: a high priority with sound or vibration makes the notification pop up on top
            // of the screen. From Android 8.0 the channel's importance decides it and these are ignored.
            .setPriority(NotificationCompat.PRIORITY_HIGH)
            .setDefaults(NotificationCompat.DEFAULT_ALL)
            .setContentIntent(open);
        NotificationManagerCompat.from(this).notify(id, builder.build());
    }
}

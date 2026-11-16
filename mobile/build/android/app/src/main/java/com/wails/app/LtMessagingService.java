package com.wails.app;

import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Context;
import android.content.Intent;
import android.os.Build;

import androidx.annotation.NonNull;
import androidx.core.app.NotificationCompat;
import androidx.core.app.NotificationManagerCompat;

import com.google.firebase.messaging.FirebaseMessagingService;
import com.google.firebase.messaging.RemoteMessage;

/**
 * 作成の知らせ（Firebase Cloud Messaging）を受ける。
 * アプリが裏にあるときは、知らせの notification の部分を Android が出す（チャンネル creation）。
 * アプリが前にあるときはここに届くので、同じ形で出す。トークンが変わったら次の起動で Go に知らせる。
 */
public class LtMessagingService extends FirebaseMessagingService {
    static final String CHANNEL = "creation";

    /** 知らせのチャンネルを作る（Android 8.0 以上で要る。何度呼んでもよい）。 */
    static void ensureChannel(Context ctx) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            NotificationChannel ch = new NotificationChannel(CHANNEL, "作成の知らせ", NotificationManager.IMPORTANCE_HIGH);
            ch.setDescription("動画の作成が終わったときと失敗したときに知らせる");
            ctx.getSystemService(NotificationManager.class).createNotificationChannel(ch);
        }
    }

    @Override
    public void onNewToken(@NonNull String token) {
        // 起動中なら Go に渡す。起動していなければ、次の起動で MainActivity が取り直して渡す。
        MainActivity a = MainActivity.current;
        if (a != null) a.sendPushToken(token);
    }

    @Override
    public void onMessageReceived(@NonNull RemoteMessage msg) {
        RemoteMessage.Notification n = msg.getNotification();
        if (n == null) return;
        ensureChannel(this);
        Intent open = new Intent(this, MainActivity.class).addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP);
        PendingIntent pi = PendingIntent.getActivity(this, 0, open, PendingIntent.FLAG_IMMUTABLE);
        NotificationCompat.Builder b = new NotificationCompat.Builder(this, CHANNEL)
                .setSmallIcon(getApplicationInfo().icon)
                .setContentTitle(n.getTitle())
                .setContentText(n.getBody())
                .setAutoCancel(true)
                .setContentIntent(pi)
                .setPriority(NotificationCompat.PRIORITY_HIGH);
        try {
            NotificationManagerCompat.from(this).notify((int) System.currentTimeMillis(), b.build());
        } catch (SecurityException e) {
            // 知らせが許されていない（Android 13 以上で許可が無い）
        }
    }
}

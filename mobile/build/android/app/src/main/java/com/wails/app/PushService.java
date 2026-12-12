package com.wails.app;

import androidx.annotation.NonNull;

import com.google.firebase.messaging.FirebaseMessagingService;

/**
 * Receives FCM events. A notification message (the relay sends one, features.md "完了と失敗をスマホに知らせる") is shown by
 * Android itself while the app is in the background, so only the token change is handled here.
 */
public class PushService extends FirebaseMessagingService {
    @Override
    public void onNewToken(@NonNull String token) {
        PushSetup.deliverToken(token);
    }
}

-keep class okhttp3.** { *; }
-dontwarn okhttp3.**
# WebRTC resolves Java classes and methods from JNI by their original names.
-keep class org.webrtc.** { *; }

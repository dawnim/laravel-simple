# WorkManager creates its Room database through reflection.
-keepclassmembers class * extends androidx.room.RoomDatabase {
    <init>();
}

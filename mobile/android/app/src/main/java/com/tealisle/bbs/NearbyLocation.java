package com.tealisle.bbs;

import static android.Manifest.permission.ACCESS_COARSE_LOCATION;
import static android.Manifest.permission.ACCESS_FINE_LOCATION;
import static android.content.pm.PackageManager.PERMISSION_GRANTED;

import android.location.Location;
import android.location.LocationManager;
import android.os.CancellationSignal;
import android.os.Handler;
import android.os.Looper;
import android.os.SystemClock;
import android.util.Log;
import androidx.core.location.LocationCompat;
import androidx.core.location.LocationManagerCompat;
import androidx.core.util.Consumer;
import com.getcapacitor.JSObject;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.CapacitorPlugin;
import com.getcapacitor.annotation.Permission;
import com.getcapacitor.annotation.PermissionCallback;
import com.google.android.gms.common.ConnectionResult;
import com.google.android.gms.common.GoogleApiAvailability;
import com.google.android.gms.location.CurrentLocationRequest;
import com.google.android.gms.location.LocationServices;
import com.google.android.gms.location.Priority;
import com.google.android.gms.tasks.CancellationTokenSource;

@CapacitorPlugin(name = "NearbyLocation", permissions = {
    @Permission(alias = "location", strings = { ACCESS_COARSE_LOCATION, ACCESS_FINE_LOCATION })
})
public class NearbyLocation extends Plugin {
    private static final int MAX_AGE_MS = 30_000;
    private final Handler main = new Handler(Looper.getMainLooper());
    private PluginCall pending;
    private CancellationTokenSource source;
    private Location best;
    private final Runnable timeout = () -> finish(best == null ? "OS-PLUG-GLOC-0010" : null);

    @PluginMethod
    public void current(PluginCall call) {
        main.post(() -> {
            finish("cancelled");
            pending = call;
            if (getContext().checkSelfPermission(ACCESS_COARSE_LOCATION) == PERMISSION_GRANTED) locate(call);
            else requestPermissionForAlias("location", call, "locate");
        });
    }

    @PermissionCallback
    private void locate(PluginCall call) {
        if (call == null || pending != call) return;
        var context = getContext();
        var manager = context.getSystemService(LocationManager.class);
        if (context.checkSelfPermission(ACCESS_COARSE_LOCATION) != PERMISSION_GRANTED) {
            finish("OS-PLUG-GLOC-0003");
            return;
        }
        if (!LocationManagerCompat.isLocationEnabled(manager)) {
            finish("OS-PLUG-GLOC-0007");
            return;
        }

        source = new CancellationTokenSource();
        main.postDelayed(timeout, 30_000);
        Consumer<Location> accept = location -> {
            if (pending != call || location == null || !location.hasAccuracy()) return;
            if (SystemClock.elapsedRealtime() - LocationCompat.getElapsedRealtimeMillis(location) > MAX_AGE_MS) return;
            // 粗略定位先到时，给更准确的结果留两秒，避免搜到相邻街区。
            if (best != null && location.getAccuracy() >= best.getAccuracy()) return;
            boolean first = best == null;
            best = location;
            if (best.getAccuracy() <= 100) finish(null);
            else if (first) main.postDelayed(timeout, 2_000);
        };

        // Google 服务可用也可能一直取不到坐标，系统定位独立运行。
        for (String provider : manager.getProviders(true)) {
            if (LocationManager.PASSIVE_PROVIDER.equals(provider)) continue;
            var signal = new CancellationSignal();
            source.getToken().onCanceledRequested(signal::cancel);
            try {
                LocationManagerCompat.getCurrentLocation(manager, provider, signal, main::post, accept);
            } catch (SecurityException | IllegalArgumentException e) {
                Log.w("NearbyLocation", provider + " unavailable", e);
            }
        }
        try {
            if (GoogleApiAvailability.getInstance().isGooglePlayServicesAvailable(context) != ConnectionResult.SUCCESS) return;
            boolean precise = context.checkSelfPermission(ACCESS_FINE_LOCATION) == PERMISSION_GRANTED;
            var request = new CurrentLocationRequest.Builder()
                .setPriority(precise ? Priority.PRIORITY_HIGH_ACCURACY : Priority.PRIORITY_BALANCED_POWER_ACCURACY)
                .setMaxUpdateAgeMillis(MAX_AGE_MS).build();
            LocationServices.getFusedLocationProviderClient(context)
                .getCurrentLocation(request, source.getToken()).addOnSuccessListener(accept::accept);
        } catch (RuntimeException e) {
            Log.w("NearbyLocation", "Google location unavailable", e);
        }
    }

    private void finish(String error) {
        if (pending == null) return;
        main.removeCallbacks(timeout);
        if (source != null) source.cancel();
        if (error != null) pending.reject("Location unavailable", error);
        else pending.resolve(new JSObject().put("coords", new JSObject()
            .put("latitude", best.getLatitude()).put("longitude", best.getLongitude())));
        pending = null;
        source = null;
        best = null;
    }

    @PluginMethod
    public void cancel(PluginCall call) {
        main.post(() -> {
            finish("cancelled");
            call.resolve();
        });
    }

    @Override
    protected void handleOnStop() {
        finish("cancelled");
    }
}

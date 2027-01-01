package com.tealisle.bbs;

import android.content.Intent;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.content.pm.Signature;
import android.icu.text.Collator;
import android.icu.text.RuleBasedCollator;
import android.net.Uri;
import android.os.Build;
import android.provider.Settings;
import androidx.activity.result.ActivityResult;
import androidx.core.content.FileProvider;
import androidx.core.content.pm.PackageInfoCompat;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.ActivityCallback;
import com.getcapacitor.annotation.CapacitorPlugin;
import java.io.File;
import java.util.Arrays;
import java.util.Locale;

@CapacitorPlugin(name = "AppInstaller")
public class AppInstaller extends Plugin {
    private File apk;

    @Override
    public void load() {
        apk = new File(getContext().getCacheDir(), "tealisle-update.apk");
        if (apk.exists() && apk.lastModified() < new File(getContext().getApplicationInfo().sourceDir).lastModified()) {
            apk.delete();
        }
    }

    private static Signature[] signers(PackageInfo info) {
        return Build.VERSION.SDK_INT >= 28 ? info.signingInfo.getApkContentsSigners() : info.signatures;
    }

    @PluginMethod
    public void install(PluginCall call) {
        var context = getContext();
        var manager = context.getPackageManager();
        String id = context.getPackageName();
        int flags = Build.VERSION.SDK_INT >= 28
            ? PackageManager.GET_SIGNING_CERTIFICATES : PackageManager.GET_SIGNATURES;
        try {
            var current = manager.getPackageInfo(id, flags);
            var update = manager.getPackageArchiveInfo(apk.getPath(), flags);
            String version = call.getString("version");
            String minimum = call.getString("minimum");
            var versions = (RuleBasedCollator) Collator.getInstance(Locale.ROOT);
            versions.setNumericCollation(true);
            if (update == null || !id.equals(update.packageName)
                || update.versionName == null || !update.versionName.matches("[0-9]+\\.[0-9]+\\.[0-9]+")
                || (version != null && !version.equals(update.versionName))
                || (minimum != null && versions.compare(update.versionName, minimum) < 0)
                || versions.compare(update.versionName, current.versionName) <= 0
                || PackageInfoCompat.getLongVersionCode(update) <= PackageInfoCompat.getLongVersionCode(current)
                || !Arrays.equals(signers(current), signers(update))) {
                apk.delete();
                call.reject("Invalid update", "INVALID_APK");
                return;
            }
            if (!manager.canRequestPackageInstalls()) {
                if (!call.getBoolean("requestPermission", false)) {
                    call.reject("Installation not allowed", "PERMISSION_DENIED");
                    return;
                }
                Intent settings = new Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES, Uri.parse("package:" + id));
                startActivityForResult(call, settings, "onSettings");
                return;
            }
            Uri uri = FileProvider.getUriForFile(context, id + ".fileprovider", apk);
            getActivity().startActivity(new Intent(Intent.ACTION_VIEW)
                .setDataAndType(uri, "application/vnd.android.package-archive")
                .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION));
            call.resolve();
        } catch (Exception e) {
            call.reject("Cannot start installer", "INSTALL_FAILED", e);
        }
    }

    @ActivityCallback
    private void onSettings(PluginCall call, ActivityResult result) {
        if (call == null) return;
        if (getContext().getPackageManager().canRequestPackageInstalls()) {
            bridge.execute(() -> install(call));
        } else {
            call.reject("Installation not allowed", "PERMISSION_DENIED");
        }
    }
}

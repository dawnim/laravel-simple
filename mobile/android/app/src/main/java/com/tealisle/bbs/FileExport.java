package com.tealisle.bbs;

import android.content.ContentValues;
import android.content.Intent;
import android.net.Uri;
import android.os.Build;
import android.provider.MediaStore;
import androidx.activity.result.ActivityResult;
import com.getcapacitor.JSObject;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.ActivityCallback;
import com.getcapacitor.annotation.CapacitorPlugin;
import java.io.File;
import java.io.OutputStream;
import java.nio.file.Files;

@CapacitorPlugin(name = "FileExport")
public class FileExport extends Plugin {
    @PluginMethod
    public void save(PluginCall call) {
        if (!call.getString("id", "").matches("[0-9a-f-]{36}")) {
            call.reject("Invalid export");
            return;
        }
        String name = call.getString("name");
        String mime = call.getString("mime");
        // 旧系统也用系统文件选择器，不申请整个存储空间的读写权限。
        if (!call.getBoolean("album", false) || Build.VERSION.SDK_INT < 29) {
            Intent intent = new Intent(Intent.ACTION_CREATE_DOCUMENT)
                .addCategory(Intent.CATEGORY_OPENABLE)
                .setType(mime)
                .putExtra(Intent.EXTRA_TITLE, name);
            startActivityForResult(call, intent, "chosen");
            return;
        }

        ContentValues values = new ContentValues();
        values.put(MediaStore.Images.Media.DISPLAY_NAME, name);
        values.put(MediaStore.Images.Media.MIME_TYPE, mime);
        values.put(MediaStore.Images.Media.RELATIVE_PATH, "Pictures/TealIsle");
        try {
            Uri image = getContext().getContentResolver().insert(MediaStore.Images.Media.EXTERNAL_CONTENT_URI, values);
            write(call, image, true);
        } catch (Exception e) {
            call.reject("Image export failed", e);
        }
    }

    @ActivityCallback
    private void chosen(PluginCall call, ActivityResult result) {
        if (call == null) return;
        Intent intent = result.getData();
        if (result.getResultCode() != android.app.Activity.RESULT_OK || intent == null) {
            call.resolve(new JSObject().put("saved", false));
            return;
        }
        bridge.execute(() -> write(call, intent.getData(), false));
    }

    private void write(PluginCall call, Uri target, boolean album) {
        var resolver = getContext().getContentResolver();
        File source = new File(getContext().getCacheDir(), "tealisle-export-" + call.getString("id") + "/data");
        try (OutputStream output = resolver.openOutputStream(target)) {
            Files.copy(source.toPath(), output);
        } catch (Exception e) {
            if (album && target != null) resolver.delete(target, null, null);
            call.reject("File export failed", e);
            return;
        }
        call.resolve(new JSObject().put("saved", true));
    }
}

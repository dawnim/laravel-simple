package com.tealisle.bbs;

import android.os.Bundle;
import androidx.activity.EdgeToEdge;
import com.getcapacitor.BridgeActivity;

public class MainActivity extends BridgeActivity {

    // 扫码器与主界面属于同一应用。两者都不可见时，主界面不会再收到 onStop。
    @Override
    public void onTrimMemory(int level) {
        super.onTrimMemory(level);
        if (level == TRIM_MEMORY_UI_HIDDEN && bridge != null) {
            bridge.triggerWindowJSEvent("appUiHidden");
        }
    }

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        registerPlugin(FileExport.class);
        registerPlugin(NearbyLocation.class);
        if (BuildConfig.DIRECT_APK) registerPlugin(AppInstaller.class);
        super.onCreate(savedInstanceState);
        EdgeToEdge.enable(this);
    }
}

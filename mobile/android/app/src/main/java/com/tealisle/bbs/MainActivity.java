package com.tealisle.bbs;

import android.os.Bundle;
import androidx.activity.EdgeToEdge;
import com.getcapacitor.BridgeActivity;

public class MainActivity extends BridgeActivity {

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        registerPlugin(FileExport.class);
        super.onCreate(savedInstanceState);
        EdgeToEdge.enable(this);
    }
}

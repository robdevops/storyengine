package io.github.robdevops.campfireengine;

import android.os.Bundle;
import com.getcapacitor.BridgeActivity;

public class MainActivity extends BridgeActivity {
    @Override
    public void onCreate(Bundle state) {
        registerPlugin(Notes.class);
        super.onCreate(state);
    }
}

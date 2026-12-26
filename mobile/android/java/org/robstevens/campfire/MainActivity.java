package org.robstevens.campfire;

import android.os.Bundle;
import com.getcapacitor.BridgeActivity;

public class MainActivity extends BridgeActivity {
    @Override
    public void onCreate(Bundle state) {
        registerPlugin(Notes.class);
        if (state != null) getIntent().removeExtra(Notes.CHAT); // made again after Android closed it: the tap was an earlier one
        super.onCreate(state);
    }
}

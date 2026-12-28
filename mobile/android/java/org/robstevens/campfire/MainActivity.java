package org.robstevens.campfire;

import android.content.Intent;
import android.os.Bundle;
import com.getcapacitor.BridgeActivity;

public class MainActivity extends BridgeActivity {
    @Override
    public void onCreate(Bundle state) {
        registerPlugin(Notes.class);
        if (state != null) getIntent().removeExtra(Notes.CHAT); // made again after Android closed it: the tap was an earlier one
        if (state != null || (getIntent().getFlags() & Intent.FLAG_ACTIVITY_LAUNCHED_FROM_HISTORY) != 0) getIntent().setData(null); // (so was the link)
        super.onCreate(state);
    }
}

package x2v0.mdnote;

import android.app.Activity;
import android.content.Intent;
import android.content.SharedPreferences;
import android.graphics.Color;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.view.Gravity;
import android.view.ViewGroup;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.FrameLayout;
import android.widget.TextView;

import java.net.InetSocketAddress;
import java.net.Socket;

public class MainActivity extends Activity {
    private static final int PORT = 8333;
    private static final String URL = "http://127.0.0.1:" + PORT + "/";
    private static final int REQ_TREE = 42;
    private static final String PREFS = "mdnote";
    private static final String KEY_TREE = "saf_tree";

    private WebView webView;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);

        webView = new WebView(this);
        WebSettings s = webView.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setAllowFileAccess(false);
        s.setAllowContentAccess(false);
        webView.setWebViewClient(new WebViewClient());

        TextView openBtn = new TextView(this);
        openBtn.setText("\uD83D\uDCC1 Open file");
        openBtn.setTextColor(Color.WHITE);
        openBtn.setTextSize(14f);
        openBtn.setPadding(28, 18, 28, 18);
        openBtn.setBackgroundColor(Color.parseColor("#88000000"));
        openBtn.setOnClickListener(v -> pickTree());

        FrameLayout root = new FrameLayout(this);
        root.addView(webView, new FrameLayout.LayoutParams(
            ViewGroup.LayoutParams.MATCH_PARENT,
            ViewGroup.LayoutParams.MATCH_PARENT));
        FrameLayout.LayoutParams lp = new FrameLayout.LayoutParams(
            ViewGroup.LayoutParams.WRAP_CONTENT,
            ViewGroup.LayoutParams.WRAP_CONTENT,
            Gravity.TOP | Gravity.START);
        lp.setMargins(24, 100, 0, 0);
        root.addView(openBtn, lp);
        setContentView(root);

        startServerService();
        waitForServerAndLoad();
    }

    private void startServerService() {
        Intent svc = new Intent(this, ServerService.class);
        SharedPreferences sp = getSharedPreferences(PREFS, MODE_PRIVATE);
        String tree = sp.getString(KEY_TREE, null);
        if (tree != null) {
            svc.putExtra(KEY_TREE, tree);
        }
        if (Build.VERSION.SDK_INT >= 26) {
            startForegroundService(svc);
        } else {
            startService(svc);
        }
    }

    private void pickTree() {
        Intent i = new Intent(Intent.ACTION_OPEN_DOCUMENT_TREE);
        i.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION
                | Intent.FLAG_GRANT_PERSISTABLE_URI_PERMISSION
                | Intent.FLAG_GRANT_PREFIX_URI_PERMISSION);
        startActivityForResult(i, REQ_TREE);
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        super.onActivityResult(requestCode, resultCode, data);
        if (requestCode != REQ_TREE || resultCode != RESULT_OK || data == null) {
            return;
        }
        Uri tree = data.getData();
        if (tree == null) return;
        try {
            getContentResolver().takePersistableUriPermission(
                tree, Intent.FLAG_GRANT_READ_URI_PERMISSION);
        } catch (SecurityException e) {
            // Persistable permission may already be held; proceed.
        }
        SharedPreferences sp = getSharedPreferences(PREFS, MODE_PRIVATE);
        sp.edit().putString(KEY_TREE, tree.toString()).apply();
        startServerService();
        waitForServerAndLoad();
    }

    private void waitForServerAndLoad() {
        new Thread(() -> {
            long deadline = System.currentTimeMillis() + 15000;
            boolean ready = false;
            while (System.currentTimeMillis() < deadline) {
                try (Socket sock = new Socket()) {
                    sock.connect(new InetSocketAddress("127.0.0.1", PORT), 500);
                    ready = true;
                    break;
                } catch (Exception ignored) {}
                try { Thread.sleep(300); } catch (InterruptedException e) { break; }
            }
            final boolean ok = ready;
            runOnUiThread(() -> {
                if (ok) {
                    webView.loadUrl(URL);
                } else {
                    String dbg = ServerService.lastLog;
                    if (dbg == null || dbg.isEmpty()) dbg = "(no output from server process)";
                    String html = "<h1>mdnote server did not start</h1>"
                        + "<pre style=\"white-space:pre-wrap;font-size:11px;color:#ccc;background:#111;padding:8px\">"
                        + escapeHtml(dbg) + "</pre>";
                    webView.loadData(html, "text/html", "utf-8");
                }
            });
        }).start();
    }

    private static String escapeHtml(String s) {
        if (s == null) return "";
        return s.replace("&", "&amp;").replace("<", "&lt;")
                .replace(">", "&gt;").replace("\"", "&quot;");
    }
}

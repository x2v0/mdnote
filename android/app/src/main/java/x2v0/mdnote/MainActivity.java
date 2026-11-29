package x2v0.mdnote;

import android.app.Activity;
import android.content.Intent;
import android.os.Build;
import android.os.Bundle;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;

import java.net.InetSocketAddress;
import java.net.Socket;

public class MainActivity extends Activity {
    private static final int PORT = 8333;
    private static final String URL = "http://127.0.0.1:" + PORT + "/";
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
        setContentView(webView);

        Intent svc = new Intent(this, ServerService.class);
        if (Build.VERSION.SDK_INT >= 26) {
            startForegroundService(svc);
        } else {
            startService(svc);
        }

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
                    webView.loadData(
                        "<h1>mdnote server did not start</h1>"
                        + "<p>Check logcat tag <code>mdnote-server</code></p>",
                        "text/html", "utf-8");
                }
            });
        }).start();
    }
}

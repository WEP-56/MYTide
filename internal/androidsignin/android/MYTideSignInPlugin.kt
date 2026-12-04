package dev.mygo

import android.app.Activity
import android.content.*
import android.os.*
import android.graphics.Color
import android.net.Uri
import android.view.ViewGroup
import android.webkit.*
import android.widget.*
import org.json.JSONObject

class MYTideSignInPlugin : MyGoPlugin {
    private var busy = false
    override fun call(method: String, args: JSONObject, reply: PluginReply) {
        when (method) {
            "open" -> {
                if (busy || PluginHost.activity == null) {
                    reply.failure(PluginFailure("Unavailable", "A sign-in is already open or the app is not visible")); return
                }
                if (Build.VERSION.SDK_INT < 28) {
                    reply.failure(PluginFailure("Unsupported", "Isolated sign-in requires Android 9 or later")); return
                }
                busy = true
                try {
                    val intent = Intent(PluginHost.context, MYTideSignInActivity::class.java).putExtra("options", args.toString())
                    PluginHost.startForResult(intent) { code, data ->
                        busy = false
                        val cookie = data?.getStringExtra("cookie")
                        if (code == Activity.RESULT_OK && !cookie.isNullOrEmpty()) reply.success(mapOf("cookie" to cookie))
                        else reply.failure(PluginFailure("Canceled", "Sign-in canceled or failed"))
                    }
                } catch (e: Exception) {
                    busy = false
                    reply.failure(PluginFailure("OpenFailed", "Unable to open sign-in"))
                }
            }
            "close" -> {
                PluginHost.context.sendBroadcast(Intent(PluginHost.context.packageName + ".CLOSE_SIGNIN")
                    .setPackage(PluginHost.context.packageName).putExtra("id", args.optString("id")))
                reply.success(null)
            }
            else -> reply.failure(PluginFailure("NoMethod", method))
        }
    }
}

// A non-exported Activity in a separate process keeps authentication cookies
// away from every other WebView. No JS interface or app bridge is installed.
class MYTideSignInActivity : Activity() {
    companion object { private var configured = false }
    private val handler = Handler(Looper.getMainLooper())
    private var web: WebView? = null
    private var completed = false
    private var registered = false
    private var id = ""
    private var cookiesOf = ""
    private var required = emptyList<String>()
    private val closeReceiver = object : BroadcastReceiver() {
        override fun onReceive(context: Context?, intent: Intent?) {
            if (intent?.getStringExtra("id") == id) finish()
        }
    }
    private val poll = object : Runnable {
        override fun run() {
            if (completed || isFinishing) return
            val cookie = CookieManager.getInstance().getCookie(cookiesOf).orEmpty()
            val values = cookie.split(';').mapNotNull {
                val pair = it.trim().split('=', limit = 2)
                if (pair.size == 2 && pair[1].isNotEmpty()) pair[0] else null
            }.toSet()
            if (required.isNotEmpty() && required.all { values.contains(it) }) {
                completed = true
                setResult(RESULT_OK, Intent().putExtra("cookie", cookie))
                finish()
            } else handler.postDelayed(this, 400)
        }
    }
    override fun onCreate(state: Bundle?) {
        super.onCreate(state)
        setResult(RESULT_CANCELED)
        try {
            if (Build.VERSION.SDK_INT < 28) { finish(); return }
            if (!configured) { WebView.setDataDirectorySuffix("mytide-signin"); configured = true }
            val options = JSONObject(intent.getStringExtra("options") ?: "{}")
            id = options.optString("id")
            cookiesOf = options.optString("cookiesOf")
            val url = options.optString("url")
            val until = options.optJSONArray("until")
            required = if (until == null) emptyList() else (0 until until.length()).map { until.getString(it) }
            if (!http(url) || !http(cookiesOf) || required.isEmpty()) { finish(); return }
            val column = LinearLayout(this).apply { orientation = LinearLayout.VERTICAL; setBackgroundColor(Color.rgb(246,244,239)) }
            // Respect status/navigation bars on edge-to-edge Android versions.
            column.setOnApplyWindowInsetsListener { v, insets ->
                v.setPadding(insets.systemWindowInsetLeft,insets.systemWindowInsetTop,insets.systemWindowInsetRight,insets.systemWindowInsetBottom)
                insets
            }
            val bar = LinearLayout(this).apply { gravity = android.view.Gravity.CENTER_VERTICAL; setPadding(16,4,16,4) }
            bar.addView(Button(this).apply { text = "‹"; contentDescription = "Back"; setOnClickListener { finish() } },LinearLayout.LayoutParams(56.dp,48.dp))
            bar.addView(TextView(this).apply { text = options.optString("name"); textSize = 16f; setTextColor(Color.rgb(29,28,25)) },LinearLayout.LayoutParams(0,48.dp,1f))
            column.addView(bar)
            val browser = WebView(this)
            web = browser
            browser.settings.javaScriptEnabled = true
            browser.settings.domStorageEnabled = true
            browser.settings.allowFileAccess = false
            browser.settings.allowContentAccess = false
            browser.settings.mixedContentMode = WebSettings.MIXED_CONTENT_NEVER_ALLOW
            options.optString("userAgent").takeIf { it.isNotEmpty() }?.let { browser.settings.userAgentString = it }
            browser.webViewClient = object : WebViewClient() {
                override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean = !http(request.url.toString())
                override fun onReceivedError(view: WebView, request: WebResourceRequest, error: WebResourceError) {
                    if(request.isForMainFrame) Toast.makeText(this@MYTideSignInActivity,"页面加载失败，请返回重试",Toast.LENGTH_LONG).show()
                }
            }
            column.addView(browser,LinearLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT,0,1f))
            setContentView(column)
            val filter = IntentFilter(packageName + ".CLOSE_SIGNIN")
            if (Build.VERSION.SDK_INT >= 33) registerReceiver(closeReceiver,filter,Context.RECEIVER_NOT_EXPORTED)
            else registerReceiver(closeReceiver,filter)
            registered = true
            CookieManager.getInstance().removeAllCookies {
                if (!isFinishing && !isDestroyed) {
                    WebStorage.getInstance().deleteAllData()
                    browser.clearCache(true)
                    browser.loadUrl(url)
                    handler.post(poll)
                }
            }
            handler.postDelayed({ finish() },5 * 60 * 1000L)
        } catch (e: Exception) { finish() }
    }
    private fun http(url: String): Boolean = Uri.parse(url).scheme in listOf("https","http")
    private val Int.dp: Int get() = (this * resources.displayMetrics.density).toInt()
    @Deprecated("Deprecated in Java")
    override fun onBackPressed() { finish() }
    override fun onDestroy() {
        completed = true
        handler.removeCallbacksAndMessages(null)
        if (registered) unregisterReceiver(closeReceiver)
        web?.let { browser ->
            browser.stopLoading()
            (browser.parent as? ViewGroup)?.removeView(browser)
            browser.destroy()
            CookieManager.getInstance().removeAllCookies(null)
            WebStorage.getInstance().deleteAllData()
        }
        web = null
        super.onDestroy()
    }
}

package dev.mygo

import java.net.InetSocketAddress
import java.net.Proxy
import java.net.ProxySelector
import java.net.URI
import org.json.JSONObject

class MYTideNetworkPlugin : MyGoPlugin {
    override fun call(method: String, args: JSONObject, reply: PluginReply) {
        if (method != "proxy") {
            reply.failure(PluginFailure("NoMethod", method))
            return
        }
        // Android's selector follows Wi-Fi proxy/PAC settings and exclusions.
        // A VPN remains the OS route when the selector returns DIRECT.
        Thread {
            try {
                val selected = ProxySelector.getDefault()?.select(URI(args.getString("url")))?.firstOrNull()
                val address = selected?.address() as? InetSocketAddress
                if (selected == null || selected.type() == Proxy.Type.DIRECT || address == null) {
                    reply.success(emptyMap<String, Any>())
                } else {
                    reply.success(mapOf(
                        "scheme" to if (selected.type() == Proxy.Type.SOCKS) "socks5" else "http",
                        "host" to address.hostString,
                        "port" to address.port
                    ))
                }
            } catch (_: Exception) {
                reply.failure(PluginFailure("ProxyFailed", "Unable to read Android proxy settings"))
            }
        }.start()
    }
}

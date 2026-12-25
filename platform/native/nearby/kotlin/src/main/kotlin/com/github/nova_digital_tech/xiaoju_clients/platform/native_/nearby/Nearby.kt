package com.github.nova_digital_tech.xiaoju_clients.platform.native_.nearby

import android.net.nsd.NsdManager
import android.net.nsd.NsdServiceInfo
import android.net.wifi.WifiManager
import android.os.Build
import android.os.Handler
import android.os.HandlerThread
import dev.mygo.*

// The implementation of package nearby on Android.

fun makeDiscovery(): Discovery = AndroidDiscovery()

private class AndroidDiscovery : Discovery {
    private val nsd = Native.context.getSystemService(NsdManager::class.java) ?: throw NativeUnsupportedException()

    override fun advertise(kind: String, name: String, port: Long, text: Map<String, String>): AutoCloseable {
        val info = NsdServiceInfo().apply {
            serviceName = name
            serviceType = kind
            setPort(port.toInt())
            text.forEach { (k, v) -> setAttribute(k, v) }
        }
        val listener = object : NsdManager.RegistrationListener {
            override fun onServiceRegistered(info: NsdServiceInfo) {}
            override fun onRegistrationFailed(info: NsdServiceInfo, code: Int) {}
            override fun onServiceUnregistered(info: NsdServiceInfo) {}
            override fun onUnregistrationFailed(info: NsdServiceInfo, code: Int) {}
        }
        nsd.registerService(info, NsdManager.PROTOCOL_DNS_SD, listener)
        return NativeCloser { runCatching { nsd.unregisterService(listener) } } // throws when it had failed
    }

    // Android does not tell of a refusal: up to targetSdk 36 there is none to give.
    override fun browse(kind: String, found: (List<Map<String, String>>) -> Unit, denied: () -> Unit): AutoCloseable =
        Browser(nsd, kind, found)
}

/** Browser follows the services of a kind. All its state belongs to its thread. */
private class Browser(private val nsd: NsdManager, kind: String, private val found: (List<Map<String, String>>) -> Unit) :
    NsdManager.DiscoveryListener, AutoCloseable {
    private val thread = HandlerThread("nearby").apply { start() }
    private val handler = Handler(thread.looper)
    private val texts = LinkedHashMap<String, Map<String, String>>()
    private var closed = false

    // Android 14 follows each service; before, one at a time is asked for its text.
    private val followed = HashMap<String, Any>() // NsdManager.ServiceInfoCallback, unknown to older systems
    private val waiting = LinkedHashMap<String, NsdServiceInfo>()
    private var asking = false

    // Some phones drop multicast without this; from Android 13 the system sees to it.
    private val lock = if (Build.VERSION.SDK_INT >= 33) null else runCatching {
        Native.context.getSystemService(WifiManager::class.java).createMulticastLock("nearby").apply { acquire() }
    }.getOrNull()

    init {
        nsd.discoverServices(kind, NsdManager.PROTOCOL_DNS_SD, this)
    }

    private fun run(f: () -> Unit) {
        handler.post { if (!closed) f() }
    }

    override fun close() {
        handler.post {
            closed = true
            runCatching { nsd.stopServiceDiscovery(this) } // throws when it had not started
            followed.keys.toList().forEach(::unfollow)
            lock?.release()
            thread.quitSafely()
        }
    }

    private fun set(name: String, info: NsdServiceInfo) {
        texts[name] = info.attributes.mapValues { (_, v) -> v?.decodeToString() ?: "" }
        found(texts.values.toList())
    }

    private fun forget(name: String) {
        if (texts.remove(name) != null) found(texts.values.toList())
    }

    override fun onServiceFound(info: NsdServiceInfo) = run {
        val name = info.serviceName
        if (Build.VERSION.SDK_INT >= 34) {
            follow(name, info)
        } else {
            waiting[name] = info
            ask()
        }
    }

    override fun onServiceLost(info: NsdServiceInfo) = run {
        val name = info.serviceName
        waiting.remove(name)
        unfollow(name)
        forget(name)
    }

    private fun follow(name: String, info: NsdServiceInfo) {
        if (Build.VERSION.SDK_INT < 34 || name in followed) return
        val callback = object : NsdManager.ServiceInfoCallback {
            override fun onServiceInfoCallbackRegistrationFailed(code: Int) {
                followed.remove(name)
            }
            override fun onServiceUpdated(info: NsdServiceInfo) {
                if (!closed && name in followed) set(name, info)
            }
            override fun onServiceLost() = forget(name)
            override fun onServiceInfoCallbackUnregistered() {}
        }
        followed[name] = callback
        nsd.registerServiceInfoCallback(info, { handler.post(it) }, callback)
    }

    private fun unfollow(name: String) {
        val callback = followed.remove(name) ?: return
        if (Build.VERSION.SDK_INT >= 34) {
            runCatching { nsd.unregisterServiceInfoCallback(callback as NsdManager.ServiceInfoCallback) }
        }
    }

    private fun ask() {
        if (asking) return
        val (name, info) = waiting.entries.firstOrNull() ?: return
        asking = true
        @Suppress("DEPRECATION")
        nsd.resolveService(info, object : NsdManager.ResolveListener {
            override fun onServiceResolved(info: NsdServiceInfo) = run {
                asking = false
                if (waiting.remove(name) != null) set(name, info) // else lost meanwhile
                ask()
            }
            override fun onResolveFailed(info: NsdServiceInfo, code: Int) {
                // Busy with another app's, or no answer: again a little later, after the others.
                handler.postDelayed({
                    if (!closed) {
                        asking = false
                        waiting.remove(name)?.let { waiting[name] = it }
                        ask()
                    }
                }, 500)
            }
        })
    }

    override fun onDiscoveryStarted(kind: String) {}
    override fun onDiscoveryStopped(kind: String) {}
    override fun onStartDiscoveryFailed(kind: String, code: Int) {}
    override fun onStopDiscoveryFailed(kind: String, code: Int) {}
}

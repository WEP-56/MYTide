package dev.mygo

import android.app.*
import android.content.*
import android.content.pm.ServiceInfo
import android.graphics.BitmapFactory
import android.media.*
import android.media.session.*
import android.os.*
import android.util.Base64
import org.json.JSONObject

class MYTideMediaPlugin : MyGoPlugin {
    override fun call(method: String, args: JSONObject, reply: PluginReply) {
        when(method) {
            "prepare" -> {
                val service = MYTideMediaService.instance
                if(service != null) { service.prepare(reply); return }
                MYTideMediaService.waiters.add(reply)
                try {
                    PluginHost.context.startForegroundService(Intent(PluginHost.context,MYTideMediaService::class.java))
                } catch(e: Exception) {
                    MYTideMediaService.waiters.remove(reply)
                    reply.failure(PluginFailure("StartFailed","Unable to start media service"))
                }
            }
            "update" -> { MYTideMediaService.instance?.update(args); reply.success(null) }
            "clear" -> { MYTideMediaService.instance?.close(); reply.success(null) }
            else -> reply.failure(PluginFailure("NoMethod",method))
        }
    }
}

class MYTideMediaService : Service() {
    companion object {
        internal var instance: MYTideMediaService? = null
        internal val waiters = ArrayList<PluginReply>()
        private const val CHANNEL = "mytide.playback"
        private const val NOTIFICATION = 40
    }
    private lateinit var session: MediaSession
    private lateinit var audio: AudioManager
    private lateinit var focus: AudioFocusRequest
    private lateinit var wake: PowerManager.WakeLock
    private val handler = Handler(Looper.getMainLooper())
    private var data = JSONObject()
    private var focused = false
    private var playing = false
    private var foreground = false
    private var stopped = false
    private var interrupted = false
    private var artKey = ""
    private var art: android.graphics.Bitmap? = null
    private val expire = Runnable { if(!playing) { interrupted=false; close() } }
    private val noisy = object : BroadcastReceiver() {
        override fun onReceive(c: Context?, i: Intent?) {
            if(i?.action == AudioManager.ACTION_AUDIO_BECOMING_NOISY) pause(false)
        }
    }
    override fun onCreate() {
        super.onCreate()
        instance = this
        audio = getSystemService(AudioManager::class.java)
        wake = getSystemService(PowerManager::class.java).newWakeLock(PowerManager.PARTIAL_WAKE_LOCK,"MYTide:playback").apply { setReferenceCounted(false) }
        getSystemService(NotificationManager::class.java).createNotificationChannel(NotificationChannel(CHANNEL,"音乐播放",NotificationManager.IMPORTANCE_LOW).apply {
            setSound(null,null); enableVibration(false); setShowBadge(false)
        })
        session = MediaSession(this,"MYTide").apply {
            setFlags(MediaSession.FLAG_HANDLES_MEDIA_BUTTONS or MediaSession.FLAG_HANDLES_TRANSPORT_CONTROLS)
            setSessionActivity(openApp())
            setCallback(object : MediaSession.Callback() {
                override fun onPlay(){ command("play") }
                override fun onPause(){ interrupted=false;command("pause") }
                override fun onSkipToNext(){ command("next") }
                override fun onSkipToPrevious(){ command("previous") }
                override fun onSeekTo(pos: Long){command("seek",pos)}
                override fun onStop(){stopped=true;command("stop");close()}
            },handler)
            isActive = true
        }
        focus = AudioFocusRequest.Builder(AudioManager.AUDIOFOCUS_GAIN)
            .setAudioAttributes(AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_MEDIA).setContentType(AudioAttributes.CONTENT_TYPE_MUSIC).build())
            .setWillPauseWhenDucked(true)
            .setOnAudioFocusChangeListener({ change ->
                when(change) {
                    AudioManager.AUDIOFOCUS_LOSS -> {focused=false;pause(false)}
                    AudioManager.AUDIOFOCUS_LOSS_TRANSIENT,AudioManager.AUDIOFOCUS_LOSS_TRANSIENT_CAN_DUCK -> {focused=false;pause(true)}
                    AudioManager.AUDIOFOCUS_GAIN -> {
                        focused=true
                        if(interrupted){interrupted=false;command("play")}
                    }
                }
            },handler).build()
        val filter=IntentFilter(AudioManager.ACTION_AUDIO_BECOMING_NOISY)
        if(Build.VERSION.SDK_INT>=33) registerReceiver(noisy,filter,Context.RECEIVER_NOT_EXPORTED) else registerReceiver(noisy,filter)
    }
    override fun onStartCommand(intent: Intent?,flags: Int,startId: Int): Int {
        val pending=waiters.toList();waiters.clear()
        if(pending.isNotEmpty()) pending.forEach { prepare(it) }
        else when(intent?.action) {
            "play" -> command("play")
            "pause" -> {interrupted=false;command("pause")}
            "next" -> command("next")
            "previous" -> command("previous")
            "stop" -> {stopped=true;command("stop");close()}
            else -> close()
        }
        // A reclaimed process must not restart sound or a ghost notification.
        return START_NOT_STICKY
    }
    internal fun prepare(reply: PluginReply) {
        try {
            stopped=false
            handler.removeCallbacks(expire)
            // Android 15 requires a foreground service before requesting focus.
            promote()
            if(!focused) focused=audio.requestAudioFocus(focus)==AudioManager.AUDIOFOCUS_REQUEST_GRANTED
            if(!focused) {
                reply.failure(PluginFailure("FocusDenied","Audio focus was denied"))
                close();return
            }
            interrupted=false
            if(!wake.isHeld) wake.acquire()
            reply.success(null)
        } catch(e: Exception) {
            reply.failure(PluginFailure("PrepareFailed","Background playback unavailable"))
            close()
        }
    }
    internal fun update(next: JSONObject) {
        if(stopped)return
        data=next
        playing=next.optBoolean("playing")
        val key=next.optString("key")
        val encoded=next.optString("artwork")
        if(key!=artKey){art=null;artKey=key}
        if(art==null && encoded.isNotEmpty() && encoded!="null") {
            runCatching {
                val bytes=Base64.decode(encoded,Base64.DEFAULT)
                val bounds=BitmapFactory.Options().apply {inJustDecodeBounds=true}
                BitmapFactory.decodeByteArray(bytes,0,bytes.size,bounds)
                val opts=BitmapFactory.Options().apply {inSampleSize=maxOf(1,maxOf(bounds.outWidth,bounds.outHeight)/512)}
                art=BitmapFactory.decodeByteArray(bytes,0,bytes.size,opts)
            }
        }
        session.setMetadata(MediaMetadata.Builder()
            .putString(MediaMetadata.METADATA_KEY_TITLE,next.optString("title"))
            .putString(MediaMetadata.METADATA_KEY_ARTIST,next.optString("artist"))
            .putString(MediaMetadata.METADATA_KEY_ALBUM,next.optString("album"))
            .putLong(MediaMetadata.METADATA_KEY_DURATION,next.optLong("duration"))
            .putBitmap(MediaMetadata.METADATA_KEY_ALBUM_ART,art).build())
        val state=when { !playing -> PlaybackState.STATE_PAUSED;next.optBoolean("loading")->PlaybackState.STATE_BUFFERING;else->PlaybackState.STATE_PLAYING }
        session.setPlaybackState(PlaybackState.Builder().setActions(PlaybackState.ACTION_PLAY or PlaybackState.ACTION_PAUSE or PlaybackState.ACTION_PLAY_PAUSE or PlaybackState.ACTION_SKIP_TO_NEXT or PlaybackState.ACTION_SKIP_TO_PREVIOUS or PlaybackState.ACTION_SEEK_TO or PlaybackState.ACTION_STOP)
            .setState(state,next.optLong("position").coerceAtLeast(0),if(playing && state!=PlaybackState.STATE_BUFFERING)1f else 0f,SystemClock.elapsedRealtime()).build())
        handler.removeCallbacks(expire)
        if(playing) {
            promote()
            if(!wake.isHeld)wake.acquire()
        } else {
            if(wake.isHeld)wake.release()
            if(!interrupted && focused){audio.abandonAudioFocusRequest(focus);focused=false}
            if(foreground && !interrupted){stopForeground(STOP_FOREGROUND_DETACH);foreground=false}
            getSystemService(NotificationManager::class.java).notify(NOTIFICATION,notification())
            handler.postDelayed(expire,5*60*1000L)
        }
    }
    private fun promote() {
        val n=notification()
        if(Build.VERSION.SDK_INT>=29)startForeground(NOTIFICATION,n,ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PLAYBACK)
        else startForeground(NOTIFICATION,n)
        foreground=true
    }
    private fun pause(transient: Boolean) {
        interrupted=transient && playing
        if(playing)command("pause")
    }
    private fun command(action: String,position: Long=0) {
        PluginHost.emit("mytidemedia","command",mapOf("action" to action,"position" to position))
    }
    private fun openApp(): PendingIntent? = packageManager.getLaunchIntentForPackage(packageName)?.let {
        PendingIntent.getActivity(this,0,it,PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
    }
    private fun action(name: String): PendingIntent = PendingIntent.getService(this,name.hashCode(),Intent(this,MYTideMediaService::class.java).setAction(name),PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
    private fun notification(): Notification {
        val pause=playing
        return Notification.Builder(this,CHANNEL)
            .setSmallIcon(android.R.drawable.ic_media_play)
            .setContentTitle(data.optString("title").ifEmpty {"MYTide"})
            .setContentText(data.optString("artist"))
            .setLargeIcon(art).setContentIntent(openApp()).setOnlyAlertOnce(true)
            .setVisibility(Notification.VISIBILITY_PUBLIC).setCategory(Notification.CATEGORY_TRANSPORT)
            .setOngoing(playing).setDeleteIntent(action("stop"))
            .addAction(Notification.Action.Builder(android.R.drawable.ic_media_previous,"上一首",action("previous")).build())
            .addAction(Notification.Action.Builder(if(pause)android.R.drawable.ic_media_pause else android.R.drawable.ic_media_play,if(pause)"暂停" else "播放",action(if(pause)"pause" else "play")).build())
            .addAction(Notification.Action.Builder(android.R.drawable.ic_media_next,"下一首",action("next")).build())
            .setStyle(Notification.MediaStyle().setMediaSession(session.sessionToken).setShowActionsInCompactView(0,1,2)).build()
    }
    internal fun close(){stopped=true;stopSelf()}
    override fun onDestroy(){
        if(playing)command("pause")
        if(instance===this)instance=null
        handler.removeCallbacksAndMessages(null)
        unregisterReceiver(noisy)
        audio.abandonAudioFocusRequest(focus)
        if(wake.isHeld)wake.release()
        session.isActive=false;session.release()
        stopForeground(STOP_FOREGROUND_REMOVE)
        getSystemService(NotificationManager::class.java).cancel(NOTIFICATION)
        waiters.toList().forEach {it.failure(PluginFailure("Stopped","Media service stopped"))};waiters.clear()
        super.onDestroy()
    }
    override fun onBind(intent: Intent?): IBinder? = null
}

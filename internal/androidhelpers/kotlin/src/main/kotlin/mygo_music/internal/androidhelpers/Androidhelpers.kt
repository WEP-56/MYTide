package mygo_music.internal.androidhelpers

import dev.mygo.*
import android.os.Build

// The generic runner is installed with the APK. Business libraries stay in plugins.

fun makeEnvironment(): Environment = AndroidEnvironment()

private class AndroidEnvironment : Environment {
    override fun snapshot(): Info = Info(Native.context.applicationInfo.nativeLibraryDir, Build.VERSION.SDK_INT.toLong())
}

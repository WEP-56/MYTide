// The Kotlin of the native module androidhelpers: an Android library, which mygo
// build adds to the app's Gradle build. The build sets its SDK levels, Java
// and Kotlin, and its dependency on MyGo's host library (dev.mygo), which
// brings coroutines: add only what the implementation uses.
plugins {
    id("com.android.library")
    id("org.jetbrains.kotlin.android")
}

android {
    namespace = "mygo_music.internal.androidhelpers"
    // MyGo relocates Gradle's buildDirectory; the staging tool uses this
    // module-relative path consistently on local builds and CI.
    sourceSets.getByName("main").jniLibs.srcDir(file("build/mytide-helpers"))
}

// Prepare from the reviewed manifest for every build, including CI. Never reuse
// a helper left over from a different ABI or a previous manifest.
val prepareHelpers = tasks.register<Exec>("prepareMytideHelpers") {
    workingDir(projectDir.resolve("../../.."))
    commandLine("go", "run", "./scripts/androidhelpers", "-abis", providers.gradleProperty("mygoAbis").get(),
        "-ndk", providers.gradleProperty("mygoNdk").get())
}
tasks.matching { it.name == "preBuild" || it.name.endsWith("JniLibFolders") }.configureEach { dependsOn(prepareHelpers) }

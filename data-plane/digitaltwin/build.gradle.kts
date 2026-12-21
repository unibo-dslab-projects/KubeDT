plugins {
    application
    kotlin("plugin.serialization") version "2.2.20"
    id("com.gradleup.shadow") version "9.3.0"
    id("org.graalvm.buildtools.native")
}

val protobufVersion: String by rootProject.extra
val ktorVersion = "3.3.3"

dependencies {
    testImplementation(kotlin("test"))
    implementation(project(":data-plane:common"))
    implementation("com.google.protobuf:protobuf-kotlin:${protobufVersion}")
    implementation("io.ktor:ktor-server-core-jvm:${ktorVersion}")
    implementation("io.ktor:ktor-server-netty:${ktorVersion}")
    implementation("io.ktor:ktor-server-test-host:${ktorVersion}")
    implementation("io.ktor:ktor-server-websockets:${ktorVersion}")
    implementation("org.jetbrains.kotlinx:kotlinx-serialization-json:1.10.0")
}

tasks.test {
    useJUnitPlatform()
}

repositories {
    mavenCentral()
}

application {
    mainClass = "eu.eutampieri.kubedt.digitaltwin.MainKt"
}

graalvmNative {
    binaries.named("main") {
        // Require at most SSE4.2 (x86-64-v3, with AVX/AVX2, is the default), so the image also runs on older CPUs
        buildArgs.add("-march=x86-64-v2")
        // Exit on SIGTERM/SIGINT: as PID 1 in a container the process gets no signal it has no
        // handler for, so stopping it would wait out the grace period and then kill it
        buildArgs.add("--install-exit-handlers")
    }
}

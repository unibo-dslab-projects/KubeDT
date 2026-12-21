plugins {
	application
    id("com.gradleup.shadow") version "9.3.0"
    id("org.graalvm.buildtools.native")
}

val protobufVersion: String by rootProject.extra

dependencies {
	testImplementation(kotlin("test"))
    implementation(project(":data-plane:common"))
    implementation(project(":data-plane:sources:common"))
    implementation("com.google.protobuf:protobuf-kotlin:${protobufVersion}")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-core:1.10.2")
}

tasks.test {
	useJUnitPlatform()
}

repositories {
	mavenCentral()
}

application {
    mainClass = "eu.eutampieri.kubedt.sources.mqtt.MainKt"
}

/*tasks {
    shadowJar {
        val mapping = mapOf(
            "eu.eutampieri.kubedt.common" to "common",
            "eu.eutampieri.kubedt.ast" to "proto.ast",
            "eu.eutampieri.kubedt.proto" to "proto",
            )
        val base = "kubedt."
        for ((pattern, name) in mapping) relocate(pattern, "${base}${name}")
    }
}*/

graalvmNative {
    binaries.named("main") {
        // Require at most SSE4.2 (x86-64-v3, with AVX/AVX2, is the default), so the image also runs on older CPUs
        buildArgs.add("-march=x86-64-v2")
        // Exit on SIGTERM/SIGINT: as PID 1 in a container the process gets no signal it has no
        // handler for, so stopping it would wait out the grace period and then kill it
        buildArgs.add("--install-exit-handlers")
    }
}
